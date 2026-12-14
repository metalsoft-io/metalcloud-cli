package firmware_catalog

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/metalsoft-io/metalcloud-cli/pkg/api"
	"github.com/metalsoft-io/metalcloud-cli/pkg/logger"
	"github.com/metalsoft-io/metalcloud-cli/pkg/response_inspector"
	"github.com/metalsoft-io/metalcloud-cli/pkg/utils"
	sdk "github.com/metalsoft-io/metalcloud-sdk-go"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
)

type VendorCatalog struct {
	CatalogInfo             sdk.FirmwareCatalog
	Binaries                []*sdk.FirmwareBinary
	ServerTypesFilter       []string
	VendorSystemsFilter     []string
	VendorSystemsFilterEx   map[string]string
	VendorToken             string
	VendorLocalCatalogPath  string
	VendorLocalBinariesPath string
	DownloadBinaries        bool
	UploadBinaries          bool
	RepoBaseUrl             string
	RepoSshHost             string
	RepoSshPath             string
	RepoSshUser             string
	UserPrivateKeyPath      string
	KnownHostsPath          string
	IgnoreHostKeyCheck      bool
	// Force lets an NVIDIA import update a binary whose package file changed (another sha256 for the same file)
	Force bool
}

func NewVendorCatalogFromCreateOptions(options FirmwareCatalogCreateOptions) (*VendorCatalog, error) {
	if !slices.Contains(ValidVendors, options.Vendor) {
		return nil, fmt.Errorf("invalid vendor flag %s - valid options are: %v", options.Vendor, ValidVendors)
	}

	if !slices.Contains(ValidUpdateTypes, options.UpdateType) {
		return nil, fmt.Errorf("invalid update type flag %s - valid options are: %v", options.UpdateType, ValidUpdateTypes)
	}

	vendorCatalog := VendorCatalog{
		CatalogInfo: sdk.FirmwareCatalog{
			Name:       options.Name,
			Vendor:     options.Vendor,
			UpdateType: options.UpdateType,
		},
		Binaries:                []*sdk.FirmwareBinary{},
		ServerTypesFilter:       options.ServerTypesFilter,
		VendorSystemsFilter:     options.VendorSystemsFilter,
		VendorToken:             options.VendorToken,
		VendorLocalCatalogPath:  options.VendorLocalCatalogPath,
		VendorLocalBinariesPath: options.VendorLocalBinariesPath,
		DownloadBinaries:        options.DownloadBinaries,
		UploadBinaries:          options.UploadBinaries,
		RepoBaseUrl:             options.RepoBaseUrl,
		RepoSshHost:             options.RepoSshHost,
		RepoSshPath:             options.RepoSshPath,
		RepoSshUser:             options.RepoSshUser,
		UserPrivateKeyPath:      options.UserPrivateKeyPath,
		KnownHostsPath:          options.KnownHostsPath,
		IgnoreHostKeyCheck:      options.IgnoreHostKeyCheck,
		Force:                   options.Force,
	}

	if options.VendorUrl != "" {
		vendorCatalog.CatalogInfo.VendorUrl = sdk.PtrString(options.VendorUrl)
	}

	if options.Description != "" {
		vendorCatalog.CatalogInfo.Description = sdk.PtrString(options.Description)
	}

	return &vendorCatalog, nil
}

func (vc *VendorCatalog) ProcessVendorCatalog(ctx context.Context) error {
	if vc.CatalogInfo.Vendor == VendorNvidia && len(vc.ServerTypesFilter) > 0 {
		// The server types lookup matches servers by vendor, so it never finds HGX trays in OEM chassis; the
		// platforms an NVIDIA bundle supports come from its manifest (targetPlatforms)
		logger.Get().Warn().Msgf("Ignoring the server types filter %v for an NVIDIA catalog: its platforms come from the manifest targetPlatforms", vc.ServerTypesFilter)
	} else if len(vc.ServerTypesFilter) > 0 {
		logger.Get().Debug().Msgf("Server types filter provided: %v", vc.ServerTypesFilter)

		isHpe := vc.CatalogInfo.Vendor == VendorHp

		// Lookup the system models for the requested server types
		// and add them to the vendor systems filter
		systemModels, systemModelsEx, err := vc.getFilteredSystemModels(ctx)
		if err != nil {
			// For Supermicro, skip server validation errors since firmware applies to motherboard models not vendor SKUs, and we don't use the VendorSystemsFilter anyway
			if vc.CatalogInfo.Vendor == VendorSupermicro {
				logger.Get().Warn().Msgf("Unable to validate server types: %v. Continuing without validation (Supermicro doesn't require vendor model mapping).", err)
			} else {
				return fmt.Errorf("failed to lookup system models for server types: %w", err)
			}
		} else {
			logger.Get().Debug().Msgf("Filtered system models: %v", systemModels)
			logger.Get().Debug().Msgf("Filtered system models with serial numbers: %v", systemModelsEx)

			// HPE catalogs reference firmware packages by component UUID, not by
			// system model, so models from the server registry are not valid
			// VendorSystemsFilter entries for HPE - they only populate the
			// VendorServerTypesSupported metadata. The UUIDs themselves are
			// collected from the servers' firmware inventory below.
			if !isHpe {
				if len(vc.VendorSystemsFilter) > 0 {
					// Preserve user-provided VendorSystemsFilter entries in the extended map
					// before merging with API results. This ensures that explicitly provided
					// vendor system types (e.g., machine types like "7Y51") are not lost when
					// the server API does not return model information for matching servers.
					for _, system := range vc.VendorSystemsFilter {
						if _, exists := systemModelsEx[system]; !exists {
							systemModelsEx[system] = ""
						}
					}
					vc.VendorSystemsFilter = append(vc.VendorSystemsFilter, systemModels...)
				} else {
					vc.VendorSystemsFilter = systemModels
				}
				vc.VendorSystemsFilterEx = systemModelsEx
			}

			if len(systemModels) > 0 {
				vc.CatalogInfo.VendorServerTypesSupported = systemModels
			}
		}

		if isHpe {
			uuids, err := vc.getHpeFirmwareTargets(ctx)
			if err != nil {
				return fmt.Errorf("failed to look up HPE firmware targets from server inventory: %w", err)
			}
			logger.Get().Debug().Msgf("HPE firmware targets discovered from server inventory: %v", uuids)

			for _, uuid := range uuids {
				if !slices.Contains(vc.VendorSystemsFilter, uuid) {
					vc.VendorSystemsFilter = append(vc.VendorSystemsFilter, uuid)
				}
			}
		}
	}

	var err error
	switch vc.CatalogInfo.Vendor {
	case VendorDell:
		err = vc.processDellCatalog(ctx)
	case VendorHp:
		err = vc.processHpeCatalog(ctx)
	case VendorLenovo:
		err = vc.processLenovoCatalog(ctx)
	case VendorSupermicro:
		err = vc.processSupermicroCatalog(ctx)
	case VendorNvidia:
		err = vc.processNvidiaCatalog(ctx)
	default:
		return fmt.Errorf("unsupported vendor %s", vc.CatalogInfo.Vendor)
	}
	if err != nil {
		return err
	}

	vc.dropBinariesWithUnsafeExternalId()
	return nil
}

// dropBinariesWithUnsafeExternalId removes, with a warning, every binary whose
// ExternalId could not safely be used as a file path. The ExternalId comes from
// the vendor catalog (a Dell Catalog.xml path, an HPE fwrepo.json key, a Lenovo
// FixID, ...) and is later joined onto the local binaries directory, the SFTP
// repository path and the repository URL, so a crafted catalog entry such as
// "../../.ssh/authorized_keys.fwpkg" must never reach those.
func (vc *VendorCatalog) dropBinariesWithUnsafeExternalId() {
	safe := vc.Binaries[:0]
	for _, binary := range vc.Binaries {
		externalId := ""
		if binary.ExternalId != nil {
			externalId = *binary.ExternalId
		}
		if err := validateBinaryExternalId(externalId); err != nil {
			logger.Get().Warn().Msgf("Skipping binary %q: %v", binary.Name, err)
			continue
		}
		safe = append(safe, binary)
	}
	vc.Binaries = safe
}

// validateBinaryExternalId accepts a relative, slash separated path that stays
// inside the directory it is joined onto. Subdirectories are allowed: Dell
// catalog paths look like "FOLDER01234567M/1/BIOS_ABCDE_LN64_2.15.0.BIN".
func validateBinaryExternalId(externalId string) error {
	if externalId == "" {
		return fmt.Errorf("empty file name")
	}
	if strings.Contains(externalId, "\\") {
		return fmt.Errorf("%q must use forward slashes", externalId)
	}
	if !filepath.IsLocal(filepath.FromSlash(externalId)) {
		return fmt.Errorf("%q is not a relative path inside the binaries directory", externalId)
	}
	return nil
}

// repositoryRemotePath returns where a binary is uploaded on the SFTP
// repository, refusing any path that would land outside repoSshPath.
func repositoryRemotePath(repoSshPath string, externalId string) (string, error) {
	if err := validateBinaryExternalId(externalId); err != nil {
		return "", err
	}
	if repoSshPath == "" {
		return path.Clean(externalId), nil
	}
	remotePath := path.Join(repoSshPath, externalId)
	base := path.Clean(repoSshPath)
	if base != "/" && !strings.HasPrefix(remotePath, base+"/") {
		return "", fmt.Errorf("%q resolves outside the repository path %s", externalId, repoSshPath)
	}
	return remotePath, nil
}

func (vc *VendorCatalog) CreateMetalsoftCatalog(ctx context.Context) error {
	firmwareCatalogCreate := sdk.CreateFirmwareCatalog{
		Name:                       vc.CatalogInfo.Name,
		Description:                vc.CatalogInfo.Description,
		Vendor:                     vc.CatalogInfo.Vendor,
		UpdateType:                 vc.CatalogInfo.UpdateType,
		VendorUrl:                  vc.CatalogInfo.VendorUrl,
		VendorId:                   vc.CatalogInfo.VendorId,
		VendorConfiguration:        vc.CatalogInfo.VendorConfiguration,
		VendorServerTypesSupported: vc.CatalogInfo.VendorServerTypesSupported,
		VendorReleaseTimestamp:     vc.CatalogInfo.VendorReleaseTimestamp,
	}

	client := api.GetApiClient(ctx)

	// An NVIDIA bundle version is imported again into its own catalog: the catalog and its binaries are updated
	existingBinaries := map[string]*sdk.FirmwareBinary{}
	var catalogId int64
	if vc.CatalogInfo.Vendor == VendorNvidia {
		existing, err := vc.findNvidiaCatalog(ctx)
		if err != nil {
			return err
		}
		if existing != nil {
			catalogId = existing.Id
			existingBinaries, err = vc.checkExistingNvidiaBinaries(ctx, catalogId)
			if err != nil {
				return err
			}
			logger.Get().Info().Msgf("Updating firmware catalog %d (%s)", int(catalogId), *vc.CatalogInfo.VendorId)
			_, httpRes, err := client.FirmwareCatalogAPI.
				UpdateFirmwareCatalog(ctx, catalogId).
				UpdateFirmwareCatalog(sdk.UpdateFirmwareCatalog(firmwareCatalogCreate)).
				Execute()
			if err := response_inspector.InspectResponse(httpRes, err); err != nil {
				return err
			}
		}
	}

	if catalogId == 0 {
		firmwareCatalog, httpRes, err := client.FirmwareCatalogAPI.
			CreateFirmwareCatalogs(ctx).
			CreateFirmwareCatalog(firmwareCatalogCreate).
			Execute()
		if err := response_inspector.InspectResponse(httpRes, err); err != nil {
			return err
		}
		catalogId = firmwareCatalog.Id
	}

	vc.CatalogInfo.Id = catalogId
	var err error

	var sftpClient *sftp.Client
	if vc.UploadBinaries {
		authMethod, err := privateKeyFile(vc.UserPrivateKeyPath)
		if err != nil {
			return fmt.Errorf("failed to parse private key '%s': %v", vc.UserPrivateKeyPath, err)
		}

		var hostKeyCallback ssh.HostKeyCallback
		if vc.IgnoreHostKeyCheck {
			hostKeyCallback = ssh.InsecureIgnoreHostKey() // #nosec G106 -- only with --ignore-host-key-check, off by default
		} else {
			hostKeyCallback, err = knownhosts.New(vc.KnownHostsPath)
			if err != nil {
				return fmt.Errorf("could not create host key callback: %v", err)
			}
		}

		sshConfig := &ssh.ClientConfig{
			User: vc.RepoSshUser,
			Auth: []ssh.AuthMethod{
				authMethod,
			},
			HostKeyCallback: hostKeyCallback,
		}

		sshClient, err := ssh.Dial("tcp", vc.RepoSshHost, sshConfig)
		if err != nil {
			return err
		}
		defer sshClient.Close()

		sftpClient, err = sftp.NewClient(sshClient)
		if err != nil {
			return err
		}
		defer sftpClient.Close()
	}

	var repoUrl *url.URL
	if vc.RepoBaseUrl != "" {
		repoUrl, err = url.Parse(vc.RepoBaseUrl)
		if err != nil {
			return fmt.Errorf("unable to parse repo catalog URL: %v", err)
		}
	}

	for _, binary := range vc.Binaries {
		// Determine the local path to the binary
		var localPath string
		if vc.DownloadBinaries {
			// Download the binary from the vendor catalog
			localPath, err = vc.downloadBinary(binary)
			if err != nil {
				return err
			}
			if localPath == "" {
				logger.Get().Warn().Msgf("Binary %s not found at vendor URL %s - skipping", *binary.ExternalId, binary.VendorDownloadUrl)
				continue
			}
		} else {
			if vc.VendorLocalBinariesPath != "" && vc.UploadBinaries {
				// For Supermicro, the ExternalId is the extracted .bin file name in .extracted/ directory
				binariesDir := vc.VendorLocalBinariesPath
				if vc.CatalogInfo.Vendor == VendorSupermicro {
					binariesDir = filepath.Join(vc.VendorLocalBinariesPath, ".extracted")
				}
				localPath, err = localBinaryPath(binariesDir, *binary.ExternalId)
				if err != nil {
					return err
				}
			}
		}

		// Set the binary URL in the repo
		if repoUrl != nil {
			binary.CacheDownloadUrl = sdk.PtrString(repoUrl.JoinPath(*binary.ExternalId).String()) // #nosec G125 -- JoinPath cleans ../ and keeps the host; disk and SFTP paths go through validateBinaryExternalId
		} else {
			binary.CacheDownloadUrl = nil
		}

		// Upload the binary to the repository if needed
		if vc.UploadBinaries {
			remotePath, err := repositoryRemotePath(vc.RepoSshPath, *binary.ExternalId)
			if err != nil {
				return err
			}

			err = vc.uploadBinaryToRepository(sftpClient, localPath, remotePath)
			if err != nil {
				return fmt.Errorf("error uploading binary to repository: %v", err)
			}
		}

		binaryCreate := sdk.CreateFirmwareBinary{
			CatalogId:              catalogId,
			ExternalId:             binary.ExternalId,
			VendorInfoUrl:          binary.VendorInfoUrl,
			VendorDownloadUrl:      binary.VendorDownloadUrl,
			CacheDownloadUrl:       binary.CacheDownloadUrl,
			Name:                   binary.Name,
			PackageId:              binary.PackageId,
			PackageVersion:         binary.PackageVersion,
			RebootRequired:         binary.RebootRequired,
			UpdateSeverity:         binary.UpdateSeverity,
			VendorSupportedDevices: binary.VendorSupportedDevices,
			VendorSupportedSystems: binary.VendorSupportedSystems,
			VendorReleaseTimestamp: binary.VendorReleaseTimestamp,
			ComponentClass:         binary.ComponentClass,
			ComponentModel:         binary.ComponentModel,
			Prerequisites:          binary.Prerequisites,
			IsBundle:               binary.IsBundle,
			BundleSteps:            binary.BundleSteps,
			Sha256:                 binary.Sha256,
		}

		if len(binaryCreate.Name) > 255 {
			binaryCreate.Name = binaryCreate.Name[:255]
			logger.Get().Warn().Msgf("Binary name %s exceeded 255 characters, truncating to %s", binary.Name, binaryCreate.Name)
		}

		if existing := existingBinaries[*binary.ExternalId]; existing != nil {
			logger.Get().Debug().Msgf("Updating firmware binary %d of catalog %d: %v", int(existing.Id), int(catalogId), binaryCreate)

			updated, httpRes, err := client.FirmwareBinaryAPI.SetFirmwareBinary(ctx, existing.Id).
				CreateFirmwareBinary(binaryCreate).
				Execute()
			if err := response_inspector.InspectResponse(httpRes, err); err != nil {
				return err
			}

			binary.Id = updated.Id
			continue
		}

		logger.Get().Debug().Msgf("Creating firmware binary for catalog %d: %v", int(catalogId), binaryCreate)

		newBinary, httpRes, err := client.FirmwareBinaryAPI.CreateFirmwareBinary(ctx).
			CreateFirmwareBinary(binaryCreate).
			Execute()
		if err := response_inspector.InspectResponse(httpRes, err); err != nil {
			return err
		}

		binary.Id = newBinary.Id
	}

	return nil
}

// Returns a list of vendor models corresponding to the requested list of server types.
func (vc *VendorCatalog) getFilteredSystemModels(ctx context.Context) ([]string, map[string]string, error) {
	systemModels := []string{}
	systemModelsEx := map[string]string{}

	client := api.GetApiClient(ctx)

	serverTypes, httpRes, err := client.ServerTypeAPI.GetServerTypes(ctx).Execute()
	if err := response_inspector.InspectResponse(httpRes, err); err != nil {
		return nil, nil, err
	}

	for _, serverType := range serverTypes.Data {
		serverTypeIdentifier := serverType.Label

		if slices.Contains(vc.ServerTypesFilter, serverTypeIdentifier) {
			servers, httpRes, err := client.ServerAPI.GetServers(ctx).FilterServerTypeId([]string{fmt.Sprintf("%d", int(serverType.Id))}).Execute()
			if err := response_inspector.InspectResponse(httpRes, err); err != nil {
				return nil, nil, err
			}

			for _, server := range servers.Data {
				if server.Vendor == nil {
					continue
				}
				if server.Model == nil || *server.Model == "" {
					serialInfo := "unknown"
					if server.VendorSkuId != nil {
						serialInfo = *server.VendorSkuId
					}
					logger.Get().Warn().Msgf("Server with serial number %s (server type %s) has no machine type (model) set - skipping for vendor system model lookup", serialInfo, serverTypeIdentifier)
					continue
				}
				if strings.ToLower(*server.Vendor) != vc.CatalogInfo.Vendor {
					continue
				}
				if slices.Contains(systemModels, *server.Model) {
					continue
				}

				systemModels = append(systemModels, *server.Model)
				systemModelsEx[*server.Model] = *server.VendorSkuId // TODO: What if we have multiple serial numbers for the same model?
			}
		}
	}

	return systemModels, systemModelsEx, nil
}

// Downloads a binary from the vendor catalog
func (vc *VendorCatalog) downloadBinary(binary *sdk.FirmwareBinary) (string, error) {
	if binary.VendorDownloadUrl == "" {
		return "", fmt.Errorf("no vendor download URL provided for binary %s", *binary.ExternalId)
	}

	var err error
	localPath := ""
	// Set when downloading into VendorLocalBinariesPath: every write then goes
	// through it, so the catalog-supplied ExternalId cannot leave that directory.
	var binariesRoot *os.Root
	if vc.VendorLocalBinariesPath != "" {
		if err := validateBinaryExternalId(*binary.ExternalId); err != nil {
			return "", err
		}

		// Check if the local path exists
		if _, err := os.Stat(vc.VendorLocalBinariesPath); os.IsNotExist(err) {
			// Create the directory if it doesn't exist
			logger.Get().Debug().Msgf("Vendor local binaries path %s does not exist, creating it", vc.VendorLocalBinariesPath)

			err = os.MkdirAll(vc.VendorLocalBinariesPath, 0755) // #nosec G301 -- folder for firmware binaries, not secrets
			if err != nil {
				return "", fmt.Errorf("failed to create vendor local binaries path: %v", err)
			}
		}

		binariesRoot, err = os.OpenRoot(vc.VendorLocalBinariesPath)
		if err != nil {
			return "", fmt.Errorf("failed to open vendor local binaries path: %v", err)
		}
		defer binariesRoot.Close()

		localPath, err = filepath.Abs(filepath.Join(vc.VendorLocalBinariesPath, filepath.FromSlash(*binary.ExternalId)))
		if err != nil {
			return "", fmt.Errorf("error getting download binary absolute path: %v", err)
		}

		// Ensure the directory exists
		err = binariesRoot.MkdirAll(filepath.Dir(filepath.FromSlash(*binary.ExternalId)), 0755)
		if err != nil {
			return "", fmt.Errorf("failed to create directory for binary %s: %v", *binary.ExternalId, err)
		}
	} else {
		// Create a temporary file to download the binary
		tempFile, err := os.CreateTemp("", "binary_*.bin")
		if err != nil {
			return "", fmt.Errorf("failed to create temp file: %v", err)
		}
		defer os.Remove(tempFile.Name())
		tempFile.Close() // #nosec G104 -- empty temp file closed only to reuse its name

		localPath = tempFile.Name()
	}

	logger.Get().Debug().Msgf("Downloading binary %s from %s to %s", *binary.ExternalId, binary.VendorDownloadUrl, localPath)

	// Download binary from vendor
	resp, err := http.Get(binary.VendorDownloadUrl)
	if err != nil {
		return "", fmt.Errorf("error downloading binary from vendor URL: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return "", nil // If the binary is not found, we can skip it
		}

		return "", fmt.Errorf("received non-OK response when downloading binary: %d", resp.StatusCode)
	}

	// Create the file
	var outFile *os.File
	if binariesRoot != nil {
		outFile, err = binariesRoot.OpenFile(filepath.FromSlash(*binary.ExternalId), os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
	} else {
		outFile, err = os.OpenFile(localPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644) // #nosec G302 -- downloaded firmware binary, not a secret
	}
	if err != nil {
		return "", fmt.Errorf("failed to open output file: %v", err)
	}
	defer outFile.Close()

	// Copy the body to the file
	_, err = io.Copy(outFile, resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to save binary to file: %v", err)
	}

	resp.Body.Close() // #nosec G104 -- closing a fully read response body
	if err := outFile.Close(); err != nil {
		return "", fmt.Errorf("failed to save binary to file: %v", err)
	}

	return localPath, nil
}

// localBinaryPath returns the path of an already present binary inside
// binariesDir, refusing an ExternalId that resolves outside it, including
// through a symlink.
func localBinaryPath(binariesDir string, externalId string) (string, error) {
	if err := validateBinaryExternalId(externalId); err != nil {
		return "", err
	}
	root, err := filepath.Abs(binariesDir)
	if err != nil {
		return "", fmt.Errorf("invalid binaries directory %s: %w", binariesDir, err)
	}
	if root, err = filepath.EvalSymlinks(root); err != nil {
		return "", fmt.Errorf("binaries directory %s is not accessible: %w", binariesDir, err)
	}
	return resolvePackageFile(root, externalId)
}

func (vc *VendorCatalog) uploadBinaryToRepository(sftpClient *sftp.Client, binaryPath string, remotePath string) error {
	srcFile, err := os.Open(binaryPath) // #nosec G304 -- path comes from the CLI user's flags or config
	if err != nil {
		return err
	}
	defer srcFile.Close()

	logger.Get().Debug().Msgf("Uploading binary %s to remote path %s", binaryPath, remotePath)

	err = sftpClient.MkdirAll(path.Dir(remotePath))
	if err != nil {
		return fmt.Errorf("failed to create remote directory: %v", err)
	}

	dstFile, err := sftpClient.Create(remotePath)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return err
	}

	return nil
}

// Reads a PEM private key file
func privateKeyFile(file string) (ssh.AuthMethod, error) {
	key, err := os.ReadFile(file) // #nosec G304 -- path comes from the CLI user's flags or config
	if err != nil {
		return nil, err
	}

	signer, err := ssh.ParsePrivateKey(key)
	if err != nil {
		return nil, err
	}

	return ssh.PublicKeys(signer), nil
}

// maxCatalogBytes caps the decompressed size of a downloaded gzip catalog, so a small crafted download
// cannot fill the disk. A variable so tests can lower it.
var maxCatalogBytes int64 = 2 << 30 // 2 GiB

func downloadGzipCatalog(url string, filePath string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36")

	client := http.DefaultClient

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("error downloading catalog: %v", resp.Status)
	}
	defer resp.Body.Close()

	gzReader, err := gzip.NewReader(resp.Body)
	if err != nil {
		return err
	}

	file, err := os.Create(filePath) // #nosec G304 -- path comes from the CLI user's flags or config
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = utils.CopyLimited(file, gzReader, maxCatalogBytes)
	if err != nil {
		return fmt.Errorf("decompressing catalog: %w", err)
	}

	return nil
}

func downloadCatalog(url string, filePath string, authToken string) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/114.0.0.0 Safari/537.36")

	if authToken != "" {
		encodedData := base64.StdEncoding.EncodeToString([]byte(authToken + ":null"))
		req.Header.Set("Authorization", "Basic "+encodedData)
	}

	client := http.DefaultClient

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("error downloading catalog: %v", resp.Status)
	}
	defer resp.Body.Close()

	file, err := os.Create(filePath) // #nosec G304 -- path comes from the CLI user's flags or config
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(file, resp.Body)
	if err != nil {
		return err
	}

	return nil
}

func readXmlDocument(filePath string, target any) error {
	// Read file content
	fileContent, err := os.ReadFile(filePath) // #nosec G304 -- path comes from the CLI user's flags or config
	if err != nil {
		return fmt.Errorf("failed to read catalog file: %v", err)
	}

	// Try to convert from UTF-16 to UTF-8 if needed
	if len(fileContent) >= 2 && ((fileContent[0] == 0xFF && fileContent[1] == 0xFE) || (fileContent[0] == 0xFE && fileContent[1] == 0xFF)) {
		// Detect endianness
		endian := unicode.LittleEndian
		if fileContent[0] == 0xFE && fileContent[1] == 0xFF {
			endian = unicode.BigEndian
		}

		// Convert to UTF-8
		decoder := unicode.UTF16(endian, unicode.UseBOM)
		utf8Content, err := decoder.NewDecoder().Bytes(fileContent)
		if err == nil {
			fileContent = utf8Content
		} else {
			fmt.Printf("Warning: Failed to convert UTF-16 to UTF-8: %v\n", err)
		}
	}

	// Try to detect BOM and remove it if present
	fileContent = removeBOM(fileContent)

	// Try to clean and normalize XML before parsing
	fileContent = cleanXML(fileContent)

	// Create a reader from the sanitized content
	reader := bytes.NewReader(fileContent)

	// Create XML decoder with charset support
	decoder := xml.NewDecoder(reader)
	decoder.CharsetReader = AdaptiveReader
	decoder.Strict = false // Be more lenient with XML parsing

	// Decode the XML into target struct
	err = decoder.Decode(target)
	if err != nil {
		return fmt.Errorf("failed to decode XML: %v", err)
	}

	return nil
}

// removeBOM removes the Byte Order Mark from the beginning of the file if present
func removeBOM(data []byte) []byte {
	// Check for UTF-8 BOM (EF BB BF)
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return data[3:]
	}
	// Check for UTF-16 LE BOM (FF FE)
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		return data[2:]
	}
	// Check for UTF-16 BE BOM (FE FF)
	if len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF {
		return data[2:]
	}
	return data
}

// cleanXML tries to fix common XML issues
func cleanXML(data []byte) []byte {
	// Convert to string for easier manipulation
	content := string(data)

	// Replace any character that's not valid in XML
	// Using double quotes instead of backticks for the regex pattern
	re := regexp.MustCompile("[^\x09\x0A\x0D\x20-\uD7FF\uE000-\uFFFD\U00010000-\U0010FFFF]")
	content = re.ReplaceAllString(content, "")

	// Ensure XML declaration is correct
	if strings.HasPrefix(content, "<?xml version=\"1.0\" encoding=\"utf-16\"?>") {
		content = strings.Replace(content, "<?xml version=\"1.0\" encoding=\"utf-16\"?>",
			"<?xml version=\"1.0\" encoding=\"utf-8\"?>", 1)
	}

	return []byte(content)
}

func AdaptiveReader(charset string, input io.Reader) (io.Reader, error) {
	switch {
	case strings.EqualFold(charset, "ISO-8859-1"):
		return charmap.ISO8859_1.NewDecoder().Reader(input), nil
	case strings.EqualFold(charset, "windows-1252"):
		return charmap.Windows1252.NewDecoder().Reader(input), nil
	case strings.EqualFold(charset, "utf-16"):
		// Try to handle UTF-16 encoded content
		data, err := io.ReadAll(input)
		if err != nil {
			return nil, err
		}

		// Use the correct UTF-16 decoder
		decoder := unicode.UTF16(unicode.LittleEndian, unicode.UseBOM)
		decoded, err := decoder.NewDecoder().Bytes(data)
		if err != nil {
			return nil, err
		}
		return bytes.NewReader(decoded), nil
	default:
		// For UTF-8 and other encodings, return as is
		return input, nil
	}
}

package firmware_catalog

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	sdk "github.com/metalsoft-io/metalcloud-sdk-go"
)

const (
	componentTypeFirmware string = "FRMW"
	componentTypeBios     string = "BIOS"

	// dellCategoryIdrac is the category value of the iDRAC firmware packages.
	dellCategoryIdrac string = "iDRAC with Lifecycle Controller"
)

type dellName struct {
	Display string `xml:"Display"`
}

type dellCriticality struct {
	Value string `xml:"value,attr"`
}

type dellImportantInfo struct {
	URL string `xml:"URL,attr"`
}

type dellCategory struct {
	Value   string `xml:"value,attr"`
	Display string `xml:"Display"`
}

type dellComponentType struct {
	Value string `xml:"value,attr"`
}

type dellDescription struct {
	Display string `xml:"Display"`
}

type dellPCIInfo struct {
	VendorID    string `xml:"vendorID,attr"`
	DeviceID    string `xml:"deviceID,attr"`
	SubVendorID string `xml:"subVendorID,attr"`
	SubDeviceID string `xml:"subDeviceID,attr"`
}

type dellDevice struct {
	ComponentID string        `xml:"componentID,attr"`
	Display     string        `xml:"Display"`
	Prefix      string        `xml:"prefix,attr"`
	PCIInfo     []dellPCIInfo `xml:"PCIInfo"`
}

type dellModel struct {
	SystemID     string `xml:"systemID,attr"`
	SystemIDType string `xml:"systemIDType,attr"`
	Display      string `xml:"Display"`
}

type dellBrand struct {
	Models  []dellModel `xml:"Model"`
	Display string      `xml:"Display"`
	Prefix  string      `xml:"prefix,attr"`
}

type dellSupportedDevices struct {
	Devices []dellDevice `xml:"Device"`
}

type dellSupportedSystems struct {
	Brands []dellBrand `xml:"Brand"`
}

type dellSoftwareComponent struct {
	XMLName          xml.Name             `xml:"SoftwareComponent"`
	DateTime         string               `xml:"dateTime,attr"`
	Path             string               `xml:"path,attr"`
	PackageID        string               `xml:"packageID,attr"`
	VendorVersion    string               `xml:"vendorVersion,attr"`
	RebootRequired   string               `xml:"rebootRequired,attr"`
	UpdateSeverity   dellCriticality      `xml:"Criticality"`
	ReleaseDate      string               `xml:"releaseDate,attr"`
	Size             string               `xml:"size,attr"`
	HashMD5          string               `xml:"hashMD5,attr"`
	Category         dellCategory         `xml:"Category"`
	ReleaseID        string               `xml:"releaseID,attr"`
	PackageType      string               `xml:"packageType,attr"`
	ImportantInfo    dellImportantInfo    `xml:"ImportantInfo"`
	ComponentType    dellComponentType    `xml:"ComponentType"`
	Name             dellName             `xml:"Name"`
	Description      dellDescription      `xml:"Description"`
	SupportedDevices dellSupportedDevices `xml:"SupportedDevices"`
	SupportedSystems dellSupportedSystems `xml:"SupportedSystems"`
}

type dellSoftwareBundle struct {
	XMLName          xml.Name             `xml:"SoftwareBundle"`
	DateTime         string               `xml:"dateTime,attr"`
	Path             string               `xml:"path,attr"`
	RebootRequired   string               `xml:"rebootRequired,attr"`
	Name             dellName             `xml:"Name"`
	SupportedDevices dellSupportedDevices `xml:"SupportedDevices"`
	SupportedSystems dellSupportedSystems `xml:"SupportedSystems"`
}

type dellManifest struct {
	BaseLocation                string                  `xml:"baseLocation,attr"`
	BaseLocationAccessProtocols string                  `xml:"baseLocationAccessProtocols,attr"`
	DateTime                    string                  `xml:"dateTime,attr"`
	Identifier                  string                  `xml:"identifier,attr"`
	ReleaseID                   string                  `xml:"releaseID,attr"`
	Version                     string                  `xml:"version,attr"`
	PredecessorID               string                  `xml:"predecessorID,attr"`
	Software                    []dellSoftwareBundle    `xml:"SoftwareBundle"`
	Components                  []dellSoftwareComponent `xml:"SoftwareComponent"`
}

func (vc *VendorCatalog) processDellCatalog(ctx context.Context) error {
	catalogUrl := ""
	if vc.CatalogInfo.VendorUrl != nil {
		catalogUrl = *vc.CatalogInfo.VendorUrl
	}

	if catalogUrl == "" && vc.VendorLocalCatalogPath == "" {
		return fmt.Errorf("no catalog source provided")
	}

	localPath := vc.VendorLocalCatalogPath

	if localPath == "" {
		// Create a temporary file to download the catalog
		tempFile, err := os.CreateTemp("", "dell_catalog_*.xml")
		if err != nil {
			return fmt.Errorf("failed to create temp file: %v", err)
		}
		defer os.Remove(tempFile.Name())
		tempFile.Close() // #nosec G104 -- empty temp file closed only to reuse its name

		localPath = tempFile.Name()

		// Download catalog from URL
		err = downloadGzipCatalog(catalogUrl, localPath)
		if err != nil {
			return fmt.Errorf("failed to download catalog: %v", err)
		}
	}

	var manifest dellManifest

	err := readXmlDocument(localPath, &manifest)
	if err != nil {
		return fmt.Errorf("error reading XML document: %v", err)
	}

	// Update vendor catalog info
	vc.CatalogInfo.VendorId = sdk.PtrString(manifest.Identifier)
	vc.CatalogInfo.VendorReleaseTimestamp = parseVendorTimestamp(manifest.DateTime)
	vc.CatalogInfo.VendorConfiguration = map[string]any{
		"baseLocation":                manifest.BaseLocation,
		"baseLocationAccessProtocols": manifest.BaseLocationAccessProtocols,
		"releaseID":                   manifest.ReleaseID,
		"version":                     manifest.Version,
		"predecessorID":               manifest.PredecessorID,
	}

	baseVendorDownloadUrl, err := url.Parse(strings.ToLower(strings.Split(manifest.BaseLocationAccessProtocols, ",")[0]) + "://" + manifest.BaseLocation)
	if err != nil {
		return fmt.Errorf("error parsing base catalog URL: %v", err)
	}

	// Process catalog components
	for _, component := range manifest.Components {
		// We only check for firmware and BIOS components
		if component.ComponentType.Value != componentTypeFirmware && component.ComponentType.Value != componentTypeBios {
			continue
		}

		includedBinary := false
		supportedSystems := []sdk.ServerFirmwareBinaryVendorSupportedSystems{}
		for _, brand := range component.SupportedSystems.Brands {
			for _, model := range brand.Models {
				if model.Display != "" {
					supportedSystems = append(supportedSystems, sdk.ServerFirmwareBinaryVendorSupportedSystems{
						Model: sdk.PtrString(model.Display),
					})
				}

				if !includedBinary {
					systemName := brand.Display + " " + model.Display
					if len(vc.VendorSystemsFilter) == 0 ||
						slices.Contains(vc.VendorSystemsFilter, systemName) ||
						slices.Contains(vc.VendorSystemsFilter, model.Display) {
						includedBinary = true
					}
				}
			}
		}

		if !includedBinary {
			continue
		}

		rebootRequired := false
		if component.RebootRequired == "true" {
			rebootRequired = true
		}

		supportedDevices := dellSupportedDevicesFromPCIInfo(component.SupportedDevices.Devices)

		timestamp, err := time.Parse("January 02, 2006", component.ReleaseDate)
		if err != nil {
			return fmt.Errorf("error parsing release date: %v", err)
		}

		severity := parseDellUpdateSeverity(component.UpdateSeverity.Value)

		firmwareBinary := sdk.FirmwareBinary{
			ExternalId:             sdk.PtrString(component.Path),
			Name:                   component.Name.Display,
			VendorInfoUrl:          sdk.PtrString(component.ImportantInfo.URL),
			VendorDownloadUrl:      baseVendorDownloadUrl.JoinPath(component.Path).String(), // #nosec G125 -- JoinPath cleans ../ and keeps the host
			CacheDownloadUrl:       nil,                                                     //	Will be set after the binary is downloaded
			PackageId:              sdk.PtrString(component.PackageID),
			PackageVersion:         sdk.PtrString(component.VendorVersion),
			RebootRequired:         rebootRequired,
			UpdateSeverity:         severity,
			VendorSupportedDevices: supportedDevices,
			VendorSupportedSystems: supportedSystems,
			VendorReleaseTimestamp: &timestamp,
			ComponentClass:         dellComponentClass(component),
		}

		vc.Binaries = append(vc.Binaries, &firmwareBinary)
	}

	return nil
}

func parseDellUpdateSeverity(dellCriticality string) string {
	switch dellCriticality {
	case "2":
		return UpdateSeverityCritical
	case "Urgent":
		return UpdateSeverityCritical
	case "1":
		return UpdateSeverityRecommended
	case "Recommended":
		return UpdateSeverityRecommended
	case "3":
		return UpdateSeverityOptional
	case "Optional":
		return UpdateSeverityOptional
	default:
		return UpdateSeverityUnknown
	}
}

// dellComponentClass returns the server component class of the BIOS and iDRAC
// packages. These carry no PCI ids, so the class is what matches them to the
// server components. Other packages are matched by their PCI ids and get no class.
func dellComponentClass(component dellSoftwareComponent) *sdk.ServerComponentClass {
	switch {
	case component.ComponentType.Value == componentTypeBios:
		return sdk.SERVERCOMPONENTCLASS_BIOS.Ptr()
	case component.Category.Value == dellCategoryIdrac:
		return sdk.SERVERCOMPONENTCLASS_BMC.Ptr()
	default:
		return nil
	}
}

// dellSupportedDevicesFromPCIInfo maps the PCIInfo entries of the supported
// devices of a Dell component to vendor supported devices. Devices without PCI
// ids (BIOS, iDRAC, ...) are skipped; BIOS and iDRAC packages are matched by
// their component class instead (see dellComponentClass). Dell writes the ids
// in upper case; they are normalized to the lower case form used by the API.
func dellSupportedDevicesFromPCIInfo(devices []dellDevice) []sdk.VendorSupportedDevice {
	supportedDevices := []sdk.VendorSupportedDevice{}
	seen := map[dellPCIInfo]bool{}

	optional := func(value string) *string {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" {
			return nil
		}
		return sdk.PtrString(value)
	}

	for _, device := range devices {
		for _, pci := range device.PCIInfo {
			if pci.VendorID == "" && pci.DeviceID == "" {
				continue
			}
			if seen[pci] {
				continue
			}
			seen[pci] = true

			supportedDevices = append(supportedDevices, sdk.VendorSupportedDevice{
				Pci: &sdk.PciIds{
					VendorId:          optional(pci.VendorID),
					DeviceId:          optional(pci.DeviceID),
					SubsystemVendorId: optional(pci.SubVendorID),
					SubsystemId:       optional(pci.SubDeviceID),
				},
			})
		}
	}

	return supportedDevices
}

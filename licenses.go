package gtfs

import (
	"slices"
	"strings"

	"github.com/OneBusAway/go-gtfs/csv"
	"github.com/OneBusAway/go-gtfs/warnings"
)

// License is a licensing declaration from licenses.txt. An empty TableName
// applies to the feed and to tables without their own declaration. Consult
// Static.UnusableLicenseTables before applying this default. Exactly one of
// SPDXID and CustomURL is set.
type License struct {
	TableName string
	SPDXID    string
	CustomURL string
}

func parseLicenses(file *csv.File) ([]License, []string, []warnings.StaticWarning) {
	tableColumn := file.OptionalColumn("licensed_table_name")
	spdxColumn := file.OptionalColumn("license_spdx_id")
	urlColumn := file.OptionalColumn("custom_license_url")

	var licenses []License
	var result []warnings.StaticWarning
	usableByTable := make(map[string]bool)
	for file.NextRow() {
		license := License{
			TableName: strings.TrimSpace(tableColumn.Read()),
			SPDXID:    strings.TrimSpace(spdxColumn.Read()),
			CustomURL: strings.TrimSpace(urlColumn.Read()),
		}
		reason := ""
		switch {
		case (license.SPDXID == "") == (license.CustomURL == ""):
			reason = "supply exactly one of license_spdx_id and custom_license_url"
			if !usableByTable[license.TableName] {
				usableByTable[license.TableName] = false
			}
		case usableByTable[license.TableName]:
			reason = "duplicate licensed_table_name"
		default:
			licenses = append(licenses, license)
			usableByTable[license.TableName] = true
			continue
		}
		result = append(result, warnings.NewStaticWarning(file, warnings.LicenseInvalid{TableName: license.TableName, Reason: reason}))
	}
	var unusable []string
	for table, usable := range usableByTable {
		if !usable {
			unusable = append(unusable, table)
		}
	}
	slices.Sort(unusable)
	return licenses, unusable, result
}

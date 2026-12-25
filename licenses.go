package gtfs

import (
	"strings"

	"github.com/OneBusAway/go-gtfs/csv"
	"github.com/OneBusAway/go-gtfs/warnings"
)

// License is a licensing declaration from licenses.txt. An empty TableName
// applies to the feed and to tables without their own declaration. Exactly
// one of SPDXID and CustomURL is set.
type License struct {
	TableName string
	SPDXID    string
	CustomURL string
}

func parseLicenses(file *csv.File) ([]License, []warnings.StaticWarning) {
	tableColumn := file.OptionalColumn("licensed_table_name")
	spdxColumn := file.OptionalColumn("license_spdx_id")
	urlColumn := file.OptionalColumn("custom_license_url")

	var licenses []License
	var result []warnings.StaticWarning
	seen := make(map[string]bool)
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
		case seen[license.TableName]:
			reason = "duplicate licensed_table_name"
		default:
			licenses = append(licenses, license)
			seen[license.TableName] = true
			continue
		}
		result = append(result, warnings.NewStaticWarning(file, warnings.LicenseInvalid{TableName: license.TableName, Reason: reason}))
	}
	return licenses, result
}

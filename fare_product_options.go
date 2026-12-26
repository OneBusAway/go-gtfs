package gtfs

// FareProductOptions returns the variants of productID available for the
// requested rider category and fare medium, in feed order. An empty categoryID
// selects the default category. Products available to any rider are included
// with or without a category. An empty mediaID imposes no media restriction.
func (feed *Static) FareProductOptions(productID, categoryID, mediaID string) []FareProduct {
	var options []FareProduct
	for _, product := range feed.FareProducts {
		if product.Id != productID {
			continue
		}
		if mediaID != "" && (product.FareMedia == nil || product.FareMedia.Id != mediaID) {
			continue
		}
		category := product.RiderCategory
		if category == nil || (categoryID == "" && category.IsDefault) || (categoryID != "" && category.Id == categoryID) {
			options = append(options, product)
		}
	}
	return options
}

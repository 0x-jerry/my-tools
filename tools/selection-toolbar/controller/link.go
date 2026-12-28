package controller

// BuildLinkForItem builds the click target for one toolbar item.
func BuildLinkForItem(item Item, selection string) (string, error) {
	if err := ValidateTemplate(item.Link); err != nil {
		return "", err
	}
	return BuildLink(item.Link, selection), nil
}

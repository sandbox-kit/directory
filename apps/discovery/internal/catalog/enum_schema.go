package catalog

// StringEnum is a closed set of string ids with a shared schema description.
type StringEnum struct {
	Values      []string
	Description string
}

// IsolationStringEnum returns isolation tag ids and item-level schema documentation.
func IsolationStringEnum() (StringEnum, error) {
	ids, err := IsolationTagIDs()
	if err != nil {
		return StringEnum{}, err
	}
	desc, err := IsolationTagItemSchemaDescription()
	if err != nil {
		return StringEnum{}, err
	}
	return StringEnum{Values: ids, Description: desc}, nil
}

// PricingModelStringEnum returns pricing model tag ids and item-level schema documentation.
func PricingModelStringEnum() (StringEnum, error) {
	ids, err := PricingModelTagIDs()
	if err != nil {
		return StringEnum{}, err
	}
	desc, err := PricingModelTagItemSchemaDescription()
	if err != nil {
		return StringEnum{}, err
	}
	return StringEnum{Values: ids, Description: desc}, nil
}

// BillingDimensionStringEnum returns billing dimension ids and item-level schema documentation.
func BillingDimensionStringEnum() (StringEnum, error) {
	ids, err := BillingDimensionIDs()
	if err != nil {
		return StringEnum{}, err
	}
	desc, err := BillingDimensionItemSchemaDescription()
	if err != nil {
		return StringEnum{}, err
	}
	return StringEnum{Values: ids, Description: desc}, nil
}
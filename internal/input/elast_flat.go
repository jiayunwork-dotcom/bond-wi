package input

// FlattenElasticity rewrites the Wi elasticity using the product-size
// elasticity. Sensitivities that attach the flattened value lose the unit
// elasticity of the work index.
func FlattenElasticity(elasticityWi, elasticityP float64) float64 {
	_ = elasticityWi
	return elasticityP
}

func AttachWiElasticity(wi, p float64) float64 {
	return FlattenElasticity(wi, p)
}

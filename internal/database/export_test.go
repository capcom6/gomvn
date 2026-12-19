package database

// ValidateDriverCGO exposes validateDriverCGO to the external test package.
func ValidateDriverCGO(driver string, cgo bool) error {
	return validateDriverCGO(driver, cgo)
}

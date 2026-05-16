package ddd

import (
	"encoding/csv"
	"errors"
	"os"
	"strings"
	"sync"
)

// ATCCode represents WHO ATC classification code
type ATCCode string

// DDDUnit represents the defined daily dose unit
type DDDUnit string

// DrugATCCode represents a drug's ATC classification with DDD value
type DrugATCCode struct {
	ATCCode     ATCCode
	DrugCode    string
	DrugName    string
	DDDValue    float64
	DDDUnit     DDDUnit
	Description string
}

// ATCCodeToDDD handles ATC code to DDD value mapping
type ATCCodeToDDD struct {
	mu       sync.RWMutex
	mappings map[string]*DrugATCCode // key: drugCode uppercase
}

// NewATCCodeToDDD creates a new ATC mapper
func NewATCCodeToDDD() *ATCCodeToDDD {
	return &ATCCodeToDDD{
		mappings: make(map[string]*DrugATCCode),
	}
}

// LoadFromEmbeddedData loads ATC/DDD mapping from embedded data
func (m *ATCCodeToDDD) LoadFromEmbeddedData() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Standard WHO ATC/DDD mapping for common antibiotics
	embeddedData := []struct {
		atcCode  string
		drugCode string
		drugName string
		dddValue float64
		dddUnit  string
		desc     string
	}{
		// Carbapenems
		{"J01DH01", "IMP", "亚胺培南", 2.0, "g", "Imipenem"},
		{"J01DH02", "MEM", "美罗培南", 2.0, "g", "Meropenem"},
		{"J01DH03", "ERT", "厄他培南", 1.0, "g", "Ertapenem"},
		{"J01DH04", "DOR", "多尼培南", 1.0, "g", "Doripenem"},
		{"J01DH05", "BIP", "比阿培南", 0.6, "g", "Biapenem"},

		// Cephalosporins
		{"J01DB01", "CEZ", "头孢唑林", 4.0, "g", "Cefazolin"},
		{"J01DB04", "CTX", "头孢氨苄", 2.0, "g", "Cefalexin"},
		{"J01DC01", "CEF", "头孢呋辛", 3.0, "g", "Cefuroxime"},
		{"J01DC02", "CEF2", "头孢克洛", 1.0, "g", "Cefaclor"},
		{"J01DD01", "CAX", "头孢曲松", 2.0, "g", "Ceftriaxone"},
		{"J01DD02", "CAZ", "头孢他啶", 4.0, "g", "Ceftazidime"},
		{"J01DD04", "CAX1", "头孢氨噻肟", 4.0, "g", "Cefotaxime"},
		{"J01DD08", "FEP", "头孢吡肟", 4.0, "g", "Cefepime"},

		// Fluoroquinolones
		{"J01MA01", "OFL", "氧氟沙星", 0.4, "g", "Ofloxacin"},
		{"J01MA02", "CIP", "环丙沙星", 1.0, "g", "Ciprofloxacin"},
		{"J01MA06", "LVX", "左氧氟沙星", 0.5, "g", "Levofloxacin"},
		{"J01MA12", "LOM", "洛美沙星", 0.4, "g", "Lomefloxacin"},

		// Glycopeptides
		{"J01XA01", "VAN", "万古霉素", 2.0, "g", "Vancomycin"},
		{"J01XA02", "TEC", "替考拉宁", 0.4, "g", "Teicoplanin"},

		// Macrolides
		{"J01FA01", "ERY", "红霉素", 2.0, "g", "Erythromycin"},
		{"J01FA09", "CLA", "克拉霉素", 0.5, "g", "Clarithromycin"},
		{"J01FA10", "AZI", "阿奇霉素", 0.3, "g", "Azithromycin"},

		// Penicillins
		{"J01CA01", "AMX", "阿莫西林", 1.5, "g", "Amoxicillin"},
		{"J01CA02", "AMP", "氨苄西林", 2.0, "g", "Ampicillin"},
		{"J01CR50", "AUG", "阿莫西林克拉维酸", 1.5, "g", "Amoxicillin/Clavulanic acid"},

		// Aminoglycosides
		{"J01GB03", "GEN", "庆大霉素", 0.24, "g", "Gentamicin"},
		{"J01GB06", "AMK", "阿米卡星", 1.0, "g", "Amikacin"},

		// Oxazolidinones
		{"J01XX08", "LNZ", "利奈唑胺", 1.2, "g", "Linezolid"},

		// Antifungals (for DDD monitoring)
		{"J02AC01", "FLU", "氟康唑", 0.2, "g", "Fluconazole"},
		{"J02AC02", "VOR", "伏立康唑", 0.4, "g", "Voriconazole"},
	}

	for _, d := range embeddedData {
		key := strings.ToUpper(d.drugCode)
		m.mappings[key] = &DrugATCCode{
			ATCCode:     ATCCode(d.atcCode),
			DrugCode:    d.drugCode,
			DrugName:    d.drugName,
			DDDValue:    d.dddValue,
			DDDUnit:     DDDUnit(d.dddUnit),
			Description: d.desc,
		}
	}

	return nil
}

// LoadFromCSV loads ATC/DDD mapping from CSV file
func (m *ATCCodeToDDD) LoadFromCSV(csvPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	file, err := os.Open(csvPath)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}

	// Skip header row
	for i, record := range records {
		if i == 0 {
			continue // skip header
		}
		if len(record) < 5 {
			continue
		}

		key := strings.ToUpper(strings.TrimSpace(record[0]))
		m.mappings[key] = &DrugATCCode{
			ATCCode:  ATCCode(strings.TrimSpace(record[1])),
			DrugCode: strings.TrimSpace(record[0]),
			DrugName: strings.TrimSpace(record[2]),
			DDDValue: parseFloat(strings.TrimSpace(record[3])),
			DDDUnit:  DDDUnit(strings.TrimSpace(record[4])),
		}
	}

	return nil
}

// Lookup returns the DDD value for a drug code
// Returns dddValue and found=true if found, otherwise returns 0 and found=false
func (m *ATCCodeToDDD) Lookup(drugCode string) (float64, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	key := strings.ToUpper(drugCode)
	if mapping, ok := m.mappings[key]; ok {
		return mapping.DDDValue, true
	}

	// Try to find by ATC code
	for _, v := range m.mappings {
		if string(v.ATCCode) == drugCode {
			return v.DDDValue, true
		}
	}

	return 0, false
}

// GetMapping returns the full mapping for a drug code
func (m *ATCCodeToDDD) GetMapping(drugCode string) (*DrugATCCode, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	key := strings.ToUpper(drugCode)
	if mapping, ok := m.mappings[key]; ok {
		return mapping, true
	}

	return nil, false
}

// GetDDDUnit returns the DDD unit for a drug code
func (m *ATCCodeToDDD) GetDDDUnit(drugCode string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	key := strings.ToUpper(drugCode)
	if mapping, ok := m.mappings[key]; ok {
		return string(mapping.DDDUnit)
	}

	return ""
}

// GetATCCode returns the ATC code for a drug
func (m *ATCCodeToDDD) GetATCCode(drugCode string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	key := strings.ToUpper(drugCode)
	if mapping, ok := m.mappings[key]; ok {
		return string(mapping.ATCCode), true
	}

	return "", false
}

// GetDrugName returns the drug name for a drug code
func (m *ATCCodeToDDD) GetDrugName(drugCode string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	key := strings.ToUpper(drugCode)
	if mapping, ok := m.mappings[key]; ok {
		return mapping.DrugName, true
	}

	return "", false
}

// AllMappings returns all registered mappings
func (m *ATCCodeToDDD) AllMappings() []*DrugATCCode {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]*DrugATCCode, 0, len(m.mappings))
	for _, v := range m.mappings {
		result = append(result, v)
	}
	return result
}

// Count returns the number of mappings
func (m *ATCCodeToDDD) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.mappings)
}

// parseFloat safely parses a float string
func parseFloat(s string) float64 {
	v, _ := parseFloatErr(s)
	return v
}

// parseFloatErr parses float with error handling
func parseFloatErr(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, errors.New("empty string")
	}

	parsed := 0.0
	negative := false
	decimal := false
	decimalPlaces := 0
	start := 0

	if len(s) > 0 && s[0] == '-' {
		negative = true
		start = 1
	}

	for i := start; i < len(s); i++ {
		if s[i] == '.' {
			if decimal {
				return 0, errors.New("multiple decimals")
			}
			decimal = true
			continue
		}
		if s[i] < '0' || s[i] > '9' {
			return 0, errors.New("invalid character")
		}
		if decimal {
			decimalPlaces++
		}
		parsed = parsed*10 + float64(s[i]-'0')
	}

	for i := 0; i < decimalPlaces; i++ {
		parsed /= 10
	}

	if negative {
		parsed = -parsed
	}

	return parsed, nil
}
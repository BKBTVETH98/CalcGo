package calcModel

// CalculateStruct Общая структура json
type CalculateStruct struct {
	ID         string `gorm:"primaryKey" json:"id"`
	EXPRESSION string `json:"expression"`
	RESULT     string `json:"result"`
}

// CalculationsRequests структура выражения, чтобы работать с patch
type CalculationsRequests struct {
	EXPRESSION string `json:"expression"`
}

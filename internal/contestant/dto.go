package contestant

type ContestantCreateRequest struct {
	Handle     string `json:"handle" binding:"required"`
	Email      string `json:"email" binding:"required"`
	Password   string `json:"password" binding:"required"`
	Name       string `json:"name" binding:"required"`
	Country    string `json:"country"`
	City       string `json:"city"`
	University string `json:"university"`
}

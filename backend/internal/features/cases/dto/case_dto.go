package dto

type CreateCaseRequest struct {
	BankName    string `json:"bank_name" binding:"required,min=2,max=100"`
	Branch      string `json:"branch" binding:"required,min=2,max=100"`
	ClientName  string `json:"client_name" binding:"required,min=2,max=100"`
	KittaNumber string `json:"kitta_number" binding:"required,max=50,regex=^[0-9]+(?:/[0-9]+)*$"`
}

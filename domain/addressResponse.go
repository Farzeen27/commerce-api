package domain

type AddressRes interface {
	Create(AddressPayload) (AddressResponse, error)
	Update(AddressPayload) (AddressResponse, error)
	GetAllByUserId(AddressRequest) []AddressPayload
	Delete(AddressRequest) (AddressResponse, error)
}

type AddressPayload struct {
	Id              string `json:"id"`
	UserId          string `json:"userid"`
	Label           string `json:"label"`
	AddressLine1    string `json:"addressline1"`
	AddressLine2    string `json:"addressline2,omitempty"`
	City            string `json:"city"`
	State           string `json:"state"`
	PostalCode      string `json:"postalcode"`
	Country         string `json:"country"`
	Deleted         int    `json:"deleted"`
	Primary         int    `json:"primary"`
	PhoneNumber     string `json:"phonenumber"`
	SecondaryNumber string `json:"secondarynumber"`
	CreatedDate     string `json:"createddate"`
	CreatedTime     string `json:"createdtime"`
	ModifiedDate    string `json:"modifieddate,omitempty"`
	ModifiedTime    string `json:"modifiedtime,omitempty"`
}

type AddressResponse struct {
	Id      string           `json:"id"`
	Token   string           `json:"token,omitempty"`
	Success bool             `json:"success"`
	Code    int              `json:"code"`
	Message string           `json:"message"`
	Data    []AddressPayload `json:"data,omitempty"`
}

type AddressRequest struct {
	Id     string `form:"id" json:"id"`
	UserId string `form:"userid" json:"userid"`
}

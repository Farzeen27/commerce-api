package domain

type UserRes interface {
	Register(UserPayload) (UserResponse, error)
	Login(LoginPayload) (UserResponse, error)
	UpdateUser(UserPayload) (UserResponse, error)
	GetById(UserRequest) (UserPayload, error)
	Logout() (UserResponse, error)
	GetAll(UserRequest) ([]UserPayload, error)
}

type UserPayload struct {
	Id           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Password     string `json:"password"`
	Token        string `json:"token,omitempty"`
	Admin        int    `json:"admin"`
	CreatedDate  string `json:"createddate"`
	CreatedTime  string `json:"createdtime"`
	ModifiedDate string `json:"modifieddate,omitempty"`
	ModifiedTime string `json:"modifiedtime,omitempty"`
}

type UserResponse struct {
	Id      string        `json:"id"`
	Token   string        `json:"token,omitempty"`
	Success bool          `json:"success"`
	Code    int           `json:"code"`
	Message string        `json:"message"`
	Data    []UserPayload `json:"data,omitempty"`
}

type LoginPayload struct {
	UserData string `json:"userdata"`
	Password string `json:"password"`
	Local    int    `json:"local"`
	Token    string `json:"token,omitempty"`
}

type UserRequest struct {
	Id           string `form:"id" json:"id"`
	BusinessName string `form:"businessname" json:"businessname"`
	Name         string `form:"name" json:"name"`
}

type DeviceTokenRequest struct {
	Id          string `json:"id"`
	DeviceToken string `json:"devicetoken"`
}

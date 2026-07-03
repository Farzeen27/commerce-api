package domain

type CategoryRes interface {
	Create(CategoryPayload) (CategoryResponse, error)
	Update(CategoryPayload) (CategoryResponse, error)
	GetById(CategoryRequest) (CategoryPayload, error)
	GetAll(CategoryRequest) []CategoryPayload
	Delete(CategoryRequest) (CategoryResponse, error)
}

type CategoryPayload struct {
	Id           string `json:"id"`
	Name         string `json:"name"`
	ImageURL     string `json:"imageurl,omitempty"`
	SortOrder    int    `json:"sortorder,omitempty"`
	TagLine      string `json:"tagline,omitempty"`
	Deleted      int    `json:"deleted"`
	CreatedDate  string `json:"createddate"`
	CreatedTime  string `json:"createdtime"`
	ModifiedDate string `json:"modifieddate,omitempty"`
	ModifiedTime string `json:"modifiedtime,omitempty"`
}

type CategoryResponse struct {
	Id      string            `json:"id"`
	Token   string            `json:"token,omitempty"`
	Success bool              `json:"success"`
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    []CategoryPayload `json:"data,omitempty"`
}

type CategoryRequest struct {
	Id   string `form:"id" json:"id"`
	Name string `form:"name" json:"name"`
}

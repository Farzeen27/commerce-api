package domain

type CollectionRes interface {
	Create(CollectionPayload) (CollectionResponse, error)
	Update(CollectionPayload) (CollectionResponse, error)
	GetAll() []CollectionPayload
	Delete(CollectionRequest) (CollectionResponse, error)
}

type CollectionPayload struct {
	Id           string `json:"id"`
	Name         string `json:"name"`
	ImageURL     string `json:"imageurl"`
	Deleted      int    `json:"deleted"`
	Tagline      string `json:"tagline,omitempty"`
	CreatedDate  string `json:"createddate"`
	CreatedTime  string `json:"createdtime"`
	ModifiedDate string `json:"modifieddate,omitempty"`
	ModifiedTime string `json:"modifiedtime,omitempty"`
}

type CollectionResponse struct {
	Id      string              `json:"id"`
	Token   string              `json:"token,omitempty"`
	Success bool                `json:"success"`
	Code    int                 `json:"code"`
	Message string              `json:"message"`
	Data    []CollectionPayload `json:"data,omitempty"`
}

type CollectionRequest struct {
	Id string `form:"id" json:"id"`
}

package domain

type ReviewRes interface {
	Create(ReviewPayload) (ReviewResponse, error)
	Update(ReviewPayload) (ReviewResponse, error)
	GetAll(ReviewRequest) []ReviewPayload
	Delete(ReviewRequest) (ReviewResponse, error)
}

type ReviewPayload struct {
	Id           string   `json:"id"`
	ProductId    string   `json:"productid"`
	UserId       string   `json:"userid"`
	UserName     string   `json:"username"`
	Rating       int      `json:"rating"`
	Title        string   `json:"title"`
	Review       string   `json:"review"`
	ImageURL     []string `json:"imageurl,omitempty"`
	Deleted      int      `json:"deleted"`
	CreatedDate  string   `json:"createddate"`
	CreatedTime  string   `json:"createdtime"`
	ModifiedDate string   `json:"modifieddate,omitempty"`
	ModifiedTime string   `json:"modifiedtime,omitempty"`
}

type ReviewResponse struct {
	Id      string          `json:"id"`
	Token   string          `json:"token,omitempty"`
	Success bool            `json:"success"`
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    []ReviewPayload `json:"data,omitempty"`
}

type ReviewRequest struct {
	Id        string `form:"id" json:"id"`
	ProductId string `form:"productid" json:"productid"`
}

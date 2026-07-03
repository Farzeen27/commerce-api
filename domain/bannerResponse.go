package domain

type BannerRes interface {
	Create(BannerPayload) (BannerResponse, error)
	Update(BannerPayload) (BannerResponse, error)
	GetAll(BannerRequest) []BannerPayload
	Delete(BannerRequest) (BannerResponse, error)
}

type BannerPayload struct {
	Id            string          `json:"id"`
	Title         string          `json:"title"`
	Deleted       int             `json:"deleted"`
	BannerDetails []BannerDetails `json:"bannerdetails,omitempty"`
	CreatedDate   string          `json:"createddate"`
	CreatedTime   string          `json:"createdtime"`
	ModifiedDate  string          `json:"modifieddate,omitempty"`
	ModifiedTime  string          `json:"modifiedtime,omitempty"`
}

type BannerDetails struct {
	Id          string `json:"id"`
	BannerId    string `json:"bannerid"`
	URL         string `json:"url,omitempty"`
	RedirectURL string `json:"redirecturl,omitempty"`
	Type        string `json:"type"`
	MovingText  string `json:"movingtext,omitempty"`
}
type BannerResponse struct {
	Id      string          `json:"id"`
	Token   string          `json:"token,omitempty"`
	Success bool            `json:"success"`
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    []BannerPayload `json:"data,omitempty"`
}

type BannerRequest struct {
	Id    string `form:"id" json:"id"`
	Title string `form:"title" json:"title"`
}

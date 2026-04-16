package ascii

const DefaultBanner = "standard"

type PageData struct {
	Text    string
	Banner  string
	Result  string
	Error   string
	Success string
}

func NewPageData() PageData {
	return PageData{
		Banner: DefaultBanner,
	}
}

type ErrorPageData struct {
	Status  int
	Message string
}

package station

type Service interface {
	GetAllStation() ([]StationResponse, err error)
}

type service struct {
	client *http.Client
}

func NewService(client *http.Client) Service {
	return &service{
		client &http.Client{
			Timeout: time.Second * 10,
		},
	}
}

func (s *service) GetAllStation() ([]StationResponse, err error) {
	//layer service
	url := "https://www.jakartamrt.co.id/id/val/stasiuns"

	//hit url
	bytesResponse, err := client.DoRequest(s.client, url)
	if err != nil {
		return
	}

	var stations []Station
	err = json.Unmarshal(bytesResponse, &stations)

	for _, item := range stations {
		response = append(response, StationResponse{
			Id:   item.ID,
			Name: item.Name,
		})
	}
	//coba keluarin response



	return
}
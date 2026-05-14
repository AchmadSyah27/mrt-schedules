package station

//ini didapatkan dari website mrt
type Station struct {
	ID   string `json:"nid"`
	Name string `json:"title"`
}

//dan ini adalah data yang akan dikirimkan ke client
type StationResponse struct {
	Id   string `json:"nid"`
	Name string `json:"name"`
}

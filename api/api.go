package api

type API struct {
	router *mux.Router
}

func NewAPI() *API {
	return &API{router: mux.NewRouter()}
}
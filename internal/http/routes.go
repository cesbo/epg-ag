package transport_http

import "net/http"

func (s *EpgAggregatorServer) Get(w http.ResponseWriter, r *http.Request) {
	Get302Response{
		Headers: Get302ResponseHeaders{
			Location: "/epg.xml",
		},
	}.VisitGetResponse(w)
}

func (s *EpgAggregatorServer) Put(w http.ResponseWriter, r *http.Request) {

}

func (s *EpgAggregatorServer) GetEpgXml(w http.ResponseWriter, r *http.Request) {

}

package response

type RanksResponse struct {
	Id       uint   `json:"id"`
	Rank     string `json:"rank"`
	RankAbbr string `json:"rankabbr"`
}

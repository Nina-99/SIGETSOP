package request

type CreateRanksRequest struct {
	Rank     string `json:"rolename" binding:"required"`
	RankAbbr string `gorm:"unique;not null" json:"rankabbr"`
}

package models

// PRStatus определяет возможные статусы запроса на слияние (Pull Request)
type PRStatus string

const (
	// StatusOpen обозначает, что PR открыт и ожидает ревью
	StatusOpen PRStatus = "OPEN"
	// StatusMerged обозначает, что PR находится в состоянии merged
	StatusMerged PRStatus = "MERGED"
)

package storage

import (
	"errors"
)

var (
	// ErrTeamNotFound возвращается, когда запрошенная команда не найдена в базе данных
	ErrTeamNotFound = errors.New("team not found")
	// ErrUserNotFound возвращается, когда запрошенный пользователь не найден в базе данных
	ErrUserNotFound = errors.New("user not found")

	// ErrTeamExists возвращается, когда попытка создать команду с именем, которое уже существует в базе данных
	ErrTeamExists = errors.New("team with this name already exists")
	// ErrPRExists возвращается, когда попытка создать PR с внешним ID, который уже существует
	ErrPRExists = errors.New("pull request with this ID already exists")

	// ErrPRNotFound возвращается, когда запрошенный Pull Request не найден в базе данных
	ErrPRNotFound = errors.New("pull request not found")
	// ErrPRMerged возвращается, когда операция пытается быть выполнена над PR со статусом merged
	ErrPRMerged = errors.New("cannot perform operation on merged PR")
	// ErrNotAssigned возвращается, когда попытка удалить или заменить ревьювера, который не назначен данному PR
	ErrNotAssigned = errors.New("user is not assigned to this PR as reviewer")
	// ErrNoCandidate возвращается, когда нет доступных активных пользователей, подходящих для выбора в качестве ревьювера или замены
	ErrNoCandidate = errors.New("no active replacement candidate in team")

	ErrCannotReassign = errors.New("cannot reassign to this PR")
)

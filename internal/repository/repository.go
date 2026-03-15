package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"practice5/internal/model"
)

// allowedColumns is a whitelist for ORDER BY and filter columns (SQL injection protection)
var allowedColumns = map[string]bool{
	"id":         true,
	"name":       true,
	"email":      true,
	"gender":     true,
	"birth_date": true,
}

// allowedOperators is a whitelist for filter operators
var allowedOperators = map[string]bool{
	"=":     true,
	"<":     true,
	">":     true,
	"ILIKE": true,
}

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// GetPaginatedUsers returns paginated, filtered, sorted users.
// All filtering is done in a SINGLE SQL query.
// Soft delete: if ShowDeleted=true → only deleted users; otherwise → only active.
func (r *Repository) GetPaginatedUsers(p model.FilterParams) (model.PaginatedResponse, error) {
	args := []interface{}{}
	argIdx := 1

	conditions := []string{}

	// Soft delete filter
	if p.ShowDeleted {
		conditions = append(conditions, "deleted_at IS NOT NULL")
	} else {
		conditions = append(conditions, "deleted_at IS NULL")
	}

	// Dynamic filters — whitelist validated
	if p.ID != nil {
		conditions = append(conditions, fmt.Sprintf("id = $%d", argIdx))
		args = append(args, *p.ID)
		argIdx++
	}
	if p.Name != nil {
		conditions = append(conditions, fmt.Sprintf("name ILIKE $%d", argIdx))
		args = append(args, "%"+*p.Name+"%")
		argIdx++
	}
	if p.Email != nil {
		conditions = append(conditions, fmt.Sprintf("email ILIKE $%d", argIdx))
		args = append(args, "%"+*p.Email+"%")
		argIdx++
	}
	if p.Gender != nil {
		conditions = append(conditions, fmt.Sprintf("gender = $%d", argIdx))
		args = append(args, *p.Gender)
		argIdx++
	}
	if p.BirthDate != nil {
		conditions = append(conditions, fmt.Sprintf("birth_date = $%d", argIdx))
		args = append(args, *p.BirthDate)
		argIdx++
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	// ORDER BY — whitelist validated, default = id ASC
	orderCol := "id"
	orderDir := "ASC"
	if p.OrderBy != "" && allowedColumns[strings.ToLower(p.OrderBy)] {
		orderCol = strings.ToLower(p.OrderBy)
	}
	if strings.ToUpper(p.OrderDir) == "DESC" {
		orderDir = "DESC"
	}
	orderClause := fmt.Sprintf("ORDER BY %s %s", orderCol, orderDir)

	// Count query
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM users %s", where)
	var totalCount int
	if err := r.db.QueryRow(countQuery, args...).Scan(&totalCount); err != nil {
		return model.PaginatedResponse{}, fmt.Errorf("count query: %w", err)
	}

	// Pagination
	offset := (p.Page - 1) * p.PageSize
	args = append(args, p.PageSize, offset)

	dataQuery := fmt.Sprintf(
		`SELECT id, name, email, gender, birth_date, deleted_at
		 FROM users
		 %s
		 %s
		 LIMIT $%d OFFSET $%d`,
		where, orderClause, argIdx, argIdx+1,
	)

	rows, err := r.db.Query(dataQuery, args...)
	if err != nil {
		return model.PaginatedResponse{}, fmt.Errorf("data query: %w", err)
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Gender, &u.BirthDate, &u.DeletedAt); err != nil {
			return model.PaginatedResponse{}, err
		}
		users = append(users, u)
	}

	return model.PaginatedResponse{
		Data:       users,
		TotalCount: totalCount,
		Page:       p.Page,
		PageSize:   p.PageSize,
	}, nil
}

// GetCommonFriends returns the list of users who are friends with BOTH user1 and user2.
// Single JOIN query — no N+1.
func (r *Repository) GetCommonFriends(userID1, userID2 int) ([]model.User, error) {
	query := `
		SELECT u.id, u.name, u.email, u.gender, u.birth_date, u.deleted_at
		FROM users u
		JOIN user_friends f1 ON f1.friend_id = u.id AND f1.user_id = $1
		JOIN user_friends f2 ON f2.friend_id = u.id AND f2.user_id = $2
		WHERE u.deleted_at IS NULL
	`
	rows, err := r.db.Query(query, userID1, userID2)
	if err != nil {
		return nil, fmt.Errorf("common friends query: %w", err)
	}
	defer rows.Close()

	friends := []model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Gender, &u.BirthDate, &u.DeletedAt); err != nil {
			return nil, err
		}
		friends = append(friends, u)
	}
	return friends, nil
}

// AddFriend adds a bidirectional friendship inside a transaction.
// If either insert fails → full rollback.
func (r *Repository) AddFriend(userID, friendID int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`INSERT INTO user_friends (user_id, friend_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, friendID,
	)
	if err != nil {
		return fmt.Errorf("insert A→B: %w", err)
	}
	_, err = tx.Exec(
		`INSERT INTO user_friends (user_id, friend_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		friendID, userID,
	)
	if err != nil {
		return fmt.Errorf("insert B→A: %w", err)
	}

	return tx.Commit()
}

// SoftDelete marks user as deleted without removing the record.
func (r *Repository) SoftDelete(userID int) error {
	now := time.Now()
	res, err := r.db.Exec(`UPDATE users SET deleted_at = $1 WHERE id = $2 AND deleted_at IS NULL`, now, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("user %d not found or already deleted", userID)
	}
	return nil
}

// GetFriendRecommendations implements "People You May Know".
// Logic: friends-of-friends, excluding existing friends and self,
//        ordered by number of mutual friends DESC. No N+1.
func (r *Repository) GetFriendRecommendations(userID int) ([]model.User, error) {
	query := `
		SELECT u.id, u.name, u.email, u.gender, u.birth_date, u.deleted_at,
		       COUNT(*) AS mutual_count
		FROM users u
		-- friends of my friends
		JOIN user_friends fof ON fof.friend_id = u.id
		JOIN user_friends mf  ON mf.friend_id  = fof.user_id AND mf.user_id = $1
		WHERE u.id != $1
		  AND u.deleted_at IS NULL
		  -- exclude already friends
		  AND u.id NOT IN (
		      SELECT friend_id FROM user_friends WHERE user_id = $1
		  )
		GROUP BY u.id, u.name, u.email, u.gender, u.birth_date, u.deleted_at
		ORDER BY mutual_count DESC
	`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("recommendations query: %w", err)
	}
	defer rows.Close()

	users := []model.User{}
	for rows.Next() {
		var u model.User
		var mutualCount int
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Gender, &u.BirthDate, &u.DeletedAt, &mutualCount); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

package services

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/wishwaprabodha/AuthenticationService/internal/constants"
	customErrors "github.com/wishwaprabodha/AuthenticationService/internal/errors"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// AdminService handles admin operations
type AdminService struct {
	userRepo       repository.IUserRepository
	roleRepo       repository.IRoleRepository
	permissionRepo repository.IPermissionRepository
	auditLogRepo   repository.IAuditLogRepository
	userRoleRepo   repository.IUserRoleRepository
	mongoDB        db.IMongoDBConnection
}

// NewAdminService creates a new admin service
func NewAdminService(
	userRepo repository.IUserRepository,
	roleRepo repository.IRoleRepository,
	permissionRepo repository.IPermissionRepository,
	auditLogRepo repository.IAuditLogRepository,
	userRoleRepo repository.IUserRoleRepository,
	mongoDB db.IMongoDBConnection,
) IAdminService {
	return &AdminService{
		userRepo:       userRepo,
		roleRepo:       roleRepo,
		permissionRepo: permissionRepo,
		auditLogRepo:   auditLogRepo,
		userRoleRepo:   userRoleRepo,
		mongoDB:        mongoDB,
	}
}

type IAdminService interface {
	// Statistics
	GetStats() (*AdminStats, error)
	// User management
	ListUsers(page, limit int, status, search string) (*PaginatedUsers, error)
	GetUser(userID string) (*models.User, error)
	UpdateUserStatus(userID, status string) error
	DeleteUser(userID string) error
	ResetUserPassword(userID, newPassword string) error
	// Audit logs
	GetUserAuditLogs(userID string, limit int) ([]models.AuditLog, error)
	// Role and permission management
	GetRoles() ([]models.Role, error)
	GetPermissions() ([]models.Permission, error)
}

type AdminStats struct {
	TotalUsers       int64 `json:"total_users"`
	ActiveUsers      int64 `json:"active_users"`
	LockedUsers      int64 `json:"locked_users"`
	DeactivatedUsers int64 `json:"deactivated_users"`
	NewUsersToday    int64 `json:"new_users_today"`
	NewUsersThisWeek int64 `json:"new_users_this_week"`
}

type PaginatedUsers struct {
	Users      []models.User  `json:"users"`
	Pagination PaginationInfo `json:"pagination"`
}

type PaginationInfo struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// GetStats returns dashboard statistics
func (s *AdminService) GetStats() (*AdminStats, error) {
	var wg sync.WaitGroup
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stats := &AdminStats{}
	usersCol := s.mongoDB.GetClient().Database("auth_local_db").Collection("users")

	var errOnce sync.Once
	var firstErr error

	setError := func(err error) {
		errOnce.Do(func() {
			firstErr = err
		})
	}

	// Total users
	wg.Add(1)
	go func() {
		defer wg.Done()
		total, err := usersCol.CountDocuments(ctx, bson.M{})
		if err != nil {
			setError(err)
			return
		}
		stats.TotalUsers = total
	}()

	// Active users
	wg.Add(1)
	go func() {
		defer wg.Done()
		active, err := usersCol.CountDocuments(ctx, bson.M{"status": constants.ACCOUNT_ACTIVATED})
		if err != nil {
			setError(err)
			return
		}
		stats.ActiveUsers = active
	}()

	// Locked users
	wg.Add(1)
	go func() {
		defer wg.Done()
		locked, err := usersCol.CountDocuments(ctx, bson.M{"status": constants.ACCOUNT_LOCKED})
		if err != nil {
			setError(err)
			return
		}
		stats.LockedUsers = locked
	}()

	// Deactivated users
	wg.Add(1)
	go func() {
		defer wg.Done()
		deactivated, err := usersCol.CountDocuments(ctx, bson.M{"status": constants.ACCOUNT_DEACTIVATED})
		if err != nil {
			setError(err)
			return
		}
		stats.DeactivatedUsers = deactivated
	}()

	// New users today
	wg.Add(1)
	go func() {
		defer wg.Done()
		today := time.Now().Truncate(24 * time.Hour)
		newToday, err := usersCol.CountDocuments(ctx, bson.M{
			"created_at": bson.M{"$gte": today},
		})
		if err != nil {
			setError(err)
			return
		}
		stats.NewUsersToday = newToday
	}()

	// New users this week
	wg.Add(1)
	go func() {
		defer wg.Done()
		weekAgo := time.Now().AddDate(0, 0, -7)
		newWeek, err := usersCol.CountDocuments(ctx, bson.M{
			"created_at": bson.M{"$gte": weekAgo},
		})
		if err != nil {
			setError(err)
			return
		}
		stats.NewUsersThisWeek = newWeek
	}()

	// Wait for all operations to complete
	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}

	return stats, nil
}

// ListUsers returns paginated list of users
func (s *AdminService) ListUsers(page, limit int, status, search string) (*PaginatedUsers, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	usersCol := s.mongoDB.GetClient().Database("auth_local_db").Collection("users")

	// Build filter
	filter := bson.M{}
	if status != "" {
		filter["status"] = status
	}
	if search != "" {
		filter["$or"] = []bson.M{
			{"email": bson.M{"$regex": search, "$options": "i"}},
			{"first_name": bson.M{"$regex": search, "$options": "i"}},
			{"last_name": bson.M{"$regex": search, "$options": "i"}},
		}
	}

	// Count total
	total, err := usersCol.CountDocuments(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Find users
	opts := options.Find().
		SetSkip(int64((page - 1) * limit)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := usersCol.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []models.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	totalPages := int(total) / limit
	if int(total)%limit > 0 {
		totalPages++
	}

	return &PaginatedUsers{
		Users: users,
		Pagination: PaginationInfo{
			Page:       page,
			Limit:      limit,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// GetUser returns a single user by ID
func (s *AdminService) GetUser(userID string) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, customErrors.ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

// UpdateUserStatus updates user status
func (s *AdminService) UpdateUserStatus(userID, status string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"status":     status,
			"updated_at": time.Now(),
		},
	}

	// If activating, reset failed attempts
	if status == constants.ACCOUNT_ACTIVATED {
		update = bson.M{
			"$set": bson.M{
				"status":                status,
				"failed_login_attempts": 0,
				"locked_until":          nil,
				"updated_at":            time.Now(),
			},
		}
	}

	usersCol := s.mongoDB.GetClient().Database("auth_local_db").Collection("users")
	// Use UpdateOne with _id filter instead of UpdateByID since we use string UUIDs, not ObjectIDs
	result, err := usersCol.UpdateOne(ctx, bson.M{"_id": userID}, update)
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return customErrors.ErrUserNotFound
	}

	return nil
}

// DeleteUser permanently deletes a user
func (s *AdminService) DeleteUser(userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	usersCol := s.mongoDB.GetClient().Database("auth_local_db").Collection("users")
	result, err := usersCol.DeleteOne(ctx, bson.M{"_id": userID})
	if err != nil {
		return err
	}

	if result.DeletedCount == 0 {
		return customErrors.ErrUserNotFound
	}

	// Also delete user-role mappings
	s.userRoleRepo.DeleteByUserID(userID)

	return nil
}

// GetUserAuditLogs returns audit logs for a user
func (s *AdminService) GetUserAuditLogs(userID string, limit int) ([]models.AuditLog, error) {
	return s.auditLogRepo.FindByUserID(userID, limit)
}

// ResetUserPassword resets a user's password (admin function)
func (s *AdminService) ResetUserPassword(userID, newPassword string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	usersCol := s.mongoDB.GetClient().Database("auth_local_db").Collection("users")
	// Use UpdateOne with _id filter instead of UpdateByID since we use string UUIDs, not ObjectIDs
	result, err := usersCol.UpdateOne(ctx, bson.M{"_id": userID}, bson.M{
		"$set": bson.M{
			"password":              newPassword,
			"failed_login_attempts": 0,
			"locked_until":          nil,
			"updated_at":            time.Now(),
		},
	})
	if err != nil {
		return err
	}

	if result.MatchedCount == 0 {
		return customErrors.ErrUserNotFound
	}

	return nil
}

// GetRoles returns all roles
func (s *AdminService) GetRoles() ([]models.Role, error) {
	return s.roleRepo.FindAll()
}

// GetPermissions returns all permissions
func (s *AdminService) GetPermissions() ([]models.Permission, error) {
	return s.permissionRepo.FindAll()
}

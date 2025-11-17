package m_company

import (
	"context"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Owner struct {
	UserID string `bson:"user_id" json:"userId"`
	Name   string `bson:"name" json:"name"`
	Email  string `bson:"email" json:"email"`
}

type Member struct {
	UserID    string     `bson:"user_id,omitempty" json:"userId,omitempty"`
	Email     string     `bson:"email" json:"email"`
	Role      string     `bson:"role" json:"role"` // owner, recruiter
	Status    string     `bson:"status" json:"status"` // pending, approved
	InvitedAt time.Time  `bson:"invited_at" json:"invitedAt"`
	JoinedAt  *time.Time `bson:"joined_at,omitempty" json:"joinedAt,omitempty"`
}

type Stats struct {
	TotalMembers      int `bson:"total_members" json:"totalMembers"`
	TotalJobs         int `bson:"total_jobs" json:"totalJobs"`
	TotalApplications int `bson:"total_applications" json:"totalApplications"`
}

type Company struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name"`
	Industry    string             `bson:"industry,omitempty" json:"industry,omitempty"`
	Website     string             `bson:"website,omitempty" json:"website,omitempty"`
	Description string             `bson:"description,omitempty" json:"description,omitempty"`
	LogoURL     string             `bson:"logo_url,omitempty" json:"logoUrl,omitempty"`
	CreatedBy   string             `bson:"created_by" json:"createdBy"` // Supabase user ID
	Owner       Owner              `bson:"owner" json:"owner"`
	Members     []Member           `bson:"members" json:"members"`
	Stats       Stats              `bson:"stats" json:"stats"`
	IsActive    bool               `bson:"is_active" json:"isActive"`
	CreatedAt   time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updatedAt"`
}

var collection *mongo.Collection

const COLLECTION = "companies"

var DATABASE string

func init() {
	DATABASE = os.Getenv("MONGO_DB")
	if DATABASE == "" {
		DATABASE = "hush"
	}
}

func SetCollection(c *mongo.Collection) {
	collection = c
}

// Create new company
func Create(company *Company) error {
	if company.ID.IsZero() {
		company.ID = primitive.NewObjectID()
	}
	company.IsActive = true
	company.CreatedAt = time.Now()
	company.UpdatedAt = time.Now()
	company.Members = []Member{}
	company.Stats = Stats{
		TotalMembers:      1, // Owner
		TotalJobs:         0,
		TotalApplications: 0,
	}

	_, err := collection.InsertOne(context.Background(), company)
	return err
}

// Get company by ID
func Get(id primitive.ObjectID) (*Company, error) {
	var company Company
	err := collection.FindOne(context.Background(), bson.M{
		"_id":       id,
		"is_active": true,
	}).Decode(&company)
	return &company, err
}

// GetByUserID gets companies where user is owner or member
func GetByUserID(userID string) ([]*Company, error) {
	filter := bson.M{
		"is_active": true,
		"$or": []bson.M{
			{"created_by": userID},
			{"members.user_id": userID},
		},
	}

	cursor, err := collection.Find(context.Background(), filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var companies []*Company
	if err := cursor.All(context.Background(), &companies); err != nil {
		return nil, err
	}

	return companies, nil
}

// Update company
func Update(id primitive.ObjectID, update bson.M) error {
	update["updated_at"] = time.Now()
	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": id, "is_active": true},
		bson.M{"$set": update},
	)
	return err
}

// Delete company (soft delete)
func Delete(id primitive.ObjectID) error {
	return Update(id, bson.M{"is_active": false})
}

// List companies with filter
func List(filter bson.M, limit int64, offset int64) ([]*Company, error) {
	if filter == nil {
		filter = bson.M{}
	}
	filter["is_active"] = true

	findOptions := options.Find()
	if limit > 0 {
		findOptions.SetLimit(limit)
	}
	if offset > 0 {
		findOptions.SetSkip(offset)
	}
	findOptions.SetSort(bson.M{"created_at": -1})

	cursor, err := collection.Find(context.Background(), filter, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var companies []*Company
	if err := cursor.All(context.Background(), &companies); err != nil {
		return nil, err
	}

	return companies, nil
}

// Count companies
func Count(filter bson.M) (int64, error) {
	if filter == nil {
		filter = bson.M{}
	}
	filter["is_active"] = true
	return collection.CountDocuments(context.Background(), filter)
}

// IsOwner checks if user is company owner
func IsOwner(companyID primitive.ObjectID, userID string) (bool, error) {
	count, err := collection.CountDocuments(context.Background(), bson.M{
		"_id":        companyID,
		"created_by": userID,
		"is_active":  true,
	})
	return count > 0, err
}

// HasAccess checks if user has access to company (owner or member)
func HasAccess(companyID primitive.ObjectID, userID string) (bool, string, error) {
	var company Company
	err := collection.FindOne(context.Background(), bson.M{
		"_id":       companyID,
		"is_active": true,
	}).Decode(&company)

	if err != nil {
		return false, "", err
	}

	// Check if owner
	if company.CreatedBy == userID {
		return true, "owner", nil
	}

	// Check if member
	for _, member := range company.Members {
		if member.UserID == userID && member.Status == "approved" {
			return true, member.Role, nil
		}
	}

	return false, "", nil
}

// AddMember adds a member to company
func AddMember(companyID primitive.ObjectID, member Member) error {
	member.InvitedAt = time.Now()
	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": companyID},
		bson.M{
			"$push": bson.M{"members": member},
			"$inc":  bson.M{"stats.total_members": 1},
			"$set":  bson.M{"updated_at": time.Now()},
		},
	)
	return err
}

// UpdateMember updates a member
func UpdateMember(companyID primitive.ObjectID, email string, update bson.M) error {
	updateDoc := bson.M{}
	for key, value := range update {
		updateDoc["members.$."+key] = value
	}
	updateDoc["updated_at"] = time.Now()

	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": companyID, "members.email": email},
		bson.M{"$set": updateDoc},
	)
	return err
}

// RemoveMember removes a member from company
func RemoveMember(companyID primitive.ObjectID, email string) error {
	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": companyID},
		bson.M{
			"$pull": bson.M{"members": bson.M{"email": email}},
			"$inc":  bson.M{"stats.total_members": -1},
			"$set":  bson.M{"updated_at": time.Now()},
		},
	)
	return err
}

// GetMember gets a specific member
func GetMember(companyID primitive.ObjectID, email string) (*Member, error) {
	var company Company
	err := collection.FindOne(context.Background(), bson.M{
		"_id":            companyID,
		"members.email":  email,
	}).Decode(&company)

	if err != nil {
		return nil, err
	}

	for _, member := range company.Members {
		if member.Email == email {
			return &member, nil
		}
	}

	return nil, mongo.ErrNoDocuments
}

// UpdateStats updates company statistics
func UpdateStats(companyID primitive.ObjectID, stats Stats) error {
	_, err := collection.UpdateOne(
		context.Background(),
		bson.M{"_id": companyID},
		bson.M{
			"$set": bson.M{
				"stats":      stats,
				"updated_at": time.Now(),
			},
		},
	)
	return err
}

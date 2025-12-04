package repository

import (
	"context"
	"errors"
	"time"

	"github.com/sefabzn/TaxiHub/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type mongoDriverRepository struct {
	collection *mongo.Collection
}

func NewMongoDriverRepository(db *mongo.Database) domain.DriverRepository {
	return &mongoDriverRepository{
		collection: db.Collection("drivers"),
	}
}

func (m *mongoDriverRepository) Create(ctx context.Context, driver *domain.Driver) (string, error) {
	// MongoDB için ObjectID oluştur
	driver.CreatedAt = time.Now()
	driver.UpdatedAt = time.Now()

	result, err := m.collection.InsertOne(ctx, driver)
	if err != nil {
		return "", err
	}

	// Oluşan ObjectID'yi Hex string olarak dön
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		return oid.Hex(), nil
	}
	return "", errors.New("failed to cast inserted id")
}

func (m *mongoDriverRepository) Update(ctx context.Context, id string, updates map[string]interface{}) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return errors.New("invalid id format")
	}

	// updatedAt alanını her güncellemede otomatik set et
	updates["updatedAt"] = time.Now()

	filter := bson.M{"_id": objID}
	update := bson.M{"$set": updates}

	_, err = m.collection.UpdateOne(ctx, filter, update)
	return err
}

func (m *mongoDriverRepository) List(ctx context.Context, page, pageSize int) ([]domain.Driver, error) {
	// Sayfalama (Pagination) mantığı
	skip := int64((page - 1) * pageSize)
	limit := int64(pageSize)

	opts := options.Find().SetSkip(skip).SetLimit(limit)

	// En son eklenenler önce gelsin
	opts.SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := m.collection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var drivers []domain.Driver
	if err := cursor.All(ctx, &drivers); err != nil {
		return nil, err
	}
	return drivers, nil
}

// FindNearby, repository kapsamında verilen tipteki taksileri döner.
// NOT: Mesafe hesabı iş kuralı olduğu için bu hesaplamayi servis katmanına bırakıyoruz
func (m *mongoDriverRepository) FindNearby(ctx context.Context, lat, lon float64, taxiType string) ([]domain.Driver, error) {
	filter := bson.M{}

	if taxiType != "" {
		filter["taxiType"] = taxiType
	} else {
		filter["taxiType"] = bson.M{"$exists": true} // Taksi tipi belirtilmemişse taxiType alanına sahip tüm kayıtları getir
	}

	cursor, err := m.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var drivers []domain.Driver
	if err := cursor.All(ctx, &drivers); err != nil {
		return nil, err
	}
	return drivers, nil
}

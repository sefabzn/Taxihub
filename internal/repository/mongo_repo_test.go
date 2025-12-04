package repository_test

import (
	"context"
	"testing"

	"github.com/sefabzn/TaxiHub/internal/domain"
	"github.com/sefabzn/TaxiHub/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// setupTestDB: Her testten önce tertemiz bir MongoDB container ayağa kaldırır.
func setupTestDB(ctx context.Context, t *testing.T) (*mongo.Database, func()) {
	// MongoDB Konteynerini Başlat (Testcontainers)
	mongodbContainer, err := mongodb.Run(ctx, "mongo:latest")
	require.NoError(t, err, "MongoDB container başlatılamadı")

	uri, err := mongodbContainer.ConnectionString(ctx)
	require.NoError(t, err, "Connection string alınamadı")

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	require.NoError(t, err, "MongoDB'ye bağlanılamadı")

	db := client.Database("taxihub_test")

	// Cleanup fonksiyonu (Test bitince çalışır)
	cleanup := func() {
		if err := mongodbContainer.Terminate(ctx); err != nil {
			t.Logf("Container kapatılırken hata: %v", err)
		}
		if err := client.Disconnect(ctx); err != nil {
			t.Logf("Client disconnect hatası: %v", err)
		}
	}

	return db, cleanup
}

func TestMongoRepository_Create(t *testing.T) {
	// Docker yoksa testi atla
	if testing.Short() {
		t.Skip("Docker olmadığı için integration test atlanıyor")
	}

	ctx := context.Background()
	db, cleanup := setupTestDB(ctx, t)
	defer cleanup()

	repo := repository.NewMongoDriverRepository(db)

	t.Run("Should create driver successfully", func(t *testing.T) {
		driver := &domain.Driver{
			FirstName: "Sefa",
			LastName:  "Bazan",
			Plate:     "34TAC123",
			TaxiType:  "sari",
			Location:  domain.Location{Lat: 41.0082, Lon: 28.9784},
		}

		id, err := repo.Create(ctx, driver)

		assert.NoError(t, err)
		assert.NotEmpty(t, id, "Oluşan ID boş olmamalı")

		var result domain.Driver

		// ID yerine Plaka ile sorguluyoruz çünkü Create metodu struct üzerindeki ID'yi güncellemiyor, sadece return ediyor.
		err = db.Collection("drivers").FindOne(ctx, bson.M{"plate": "34TAC123"}).Decode(&result)

		assert.NoError(t, err)
		assert.Equal(t, "Sefa", result.FirstName)
		assert.False(t, result.CreatedAt.IsZero(), "CreatedAt set edilmiş olmalı")
	})
}

func TestMongoRepository_FindNearby(t *testing.T) {
	if testing.Short() {
		t.Skip("Docker olmadığı için integration test atlanıyor")
	}

	ctx := context.Background()
	db, cleanup := setupTestDB(ctx, t)
	defer cleanup()

	repo := repository.NewMongoDriverRepository(db)

	driver1 := &domain.Driver{FirstName: "Sarı Taksi 1", TaxiType: "sari", Plate: "34A01", Location: domain.Location{Lat: 41.0, Lon: 29.0}}
	driver2 := &domain.Driver{FirstName: "Turkuaz Taksi 1", TaxiType: "turkuaz", Plate: "34B01", Location: domain.Location{Lat: 41.0, Lon: 29.0}}

	repo.Create(ctx, driver1)
	repo.Create(ctx, driver2)

	t.Run("Should filter by taxi type", func(t *testing.T) {
		// Sadece 'sari' taksileri iste
		results, err := repo.FindNearby(ctx, 41.0, 29.0, "sari")

		assert.NoError(t, err)
		assert.Len(t, results, 1)
		assert.Equal(t, "Sarı Taksi 1", results[0].FirstName)
	})

	t.Run("Should return all if taxi type is empty", func(t *testing.T) {
		// Tip belirtmezsek hepsini iste
		results, err := repo.FindNearby(ctx, 41.0, 29.0, "")

		assert.NoError(t, err)
		assert.Len(t, results, 2)
	})
}

func TestMongoRepository_Update(t *testing.T) {
	if testing.Short() {
		t.Skip("Docker olmadığı için integration test atlanıyor")
	}

	ctx := context.Background()
	db, cleanup := setupTestDB(ctx, t)
	defer cleanup()

	repo := repository.NewMongoDriverRepository(db)

	// kayıt oluştur
	driver := &domain.Driver{FirstName: "Mehmet", Plate: "34KCM12", TaxiType: "sari"}
	id, _ := repo.Create(ctx, driver)

	t.Run("Should update specific fields", func(t *testing.T) {
		// Güncellenecek veriler
		updates := map[string]interface{}{
			"firstName": "Mahmut",
			"taxiType":  "turkuaz",
		}

		err := repo.Update(ctx, id, updates)
		assert.NoError(t, err)

		//  Veritabanından tekrar çek ve doğrula
		var updatedDriver domain.Driver
		err = db.Collection("drivers").FindOne(ctx, bson.M{"plate": "34KCM12"}).Decode(&updatedDriver)

		assert.NoError(t, err)
		assert.Equal(t, "Mahmut", updatedDriver.FirstName)
		assert.Equal(t, "turkuaz", updatedDriver.TaxiType)

		// UpdatedAt, CreatedAt'ten sonra olmalı
		assert.True(t, updatedDriver.UpdatedAt.After(updatedDriver.CreatedAt), "UpdatedAt güncellenmiş olmalı")
	})
}

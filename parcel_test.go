package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.NotZero(t, id)

	// get
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, id, got.Number)
	require.Equal(t, parcel.Client, got.Client)
	require.Equal(t, parcel.Status, got.Status)
	require.Equal(t, parcel.Address, got.Address)
	require.Equal(t, parcel.CreatedAt, got.CreatedAt)

	// delete (registered → удалится)
	err = store.Delete(id)
	require.NoError(t, err)

	// проверить, что запись удалена
	_, err = store.Get(id)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	store := NewParcelStore(db)

	// add
	p := getTestParcel()
	id, err := store.Add(p)
	require.NoError(t, err)
	require.NotZero(t, id)
	t.Cleanup(func() { _ = store.Delete(id) }) // на случай неудач

	// set address (разрешено для registered)
	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	// check
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, got.Address)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	store := NewParcelStore(db)

	// add
	p := getTestParcel()
	id, err := store.Add(p)
	require.NoError(t, err)
	require.NotZero(t, id)
	t.Cleanup(func() { _ = store.Delete(id) })

	// set status
	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	// check
	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, got.Status)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
		// подчистим после теста
		defer store.Delete(id)
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Equal(t, len(parcels), len(storedParcels))

	// check
	for _, got := range storedParcels {
		want, ok := parcelMap[got.Number]
		require.True(t, ok, "unexpected parcel id %d", got.Number)

		require.Equal(t, want.Number, got.Number)
		require.Equal(t, want.Client, got.Client)
		require.Equal(t, want.Status, got.Status)
		require.Equal(t, want.Address, got.Address)
		require.Equal(t, want.CreatedAt, got.CreatedAt)
	}
}

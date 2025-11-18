package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func getDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)

	_ = NewParcelStore(db)

	return db
}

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

func TestAddGetDelete(t *testing.T) {
	db := getDB(t)
	store := NewParcelStore(db)

	p := getTestParcel()

	id, err := store.Add(p)
	require.NoError(t, err)
	require.NotZero(t, id)

	got, err := store.Get(id)
	require.NoError(t, err)

	require.Equal(t, p.Client, got.Client)
	require.Equal(t, p.Status, got.Status)
	require.Equal(t, p.Address, got.Address)
	require.Equal(t, p.CreatedAt, got.CreatedAt)

	err = store.Delete(id)
	require.NoError(t, err)

	_, err = store.Get(id)
	require.Error(t, err)
}

func TestSetAddress(t *testing.T) {
	db := getDB(t)
	store := NewParcelStore(db)

	p := getTestParcel()

	id, err := store.Add(p)
	require.NoError(t, err)

	newAddress := "new test address"

	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, got.Address)
}

func TestSetStatus(t *testing.T) {
	db := getDB(t)
	store := NewParcelStore(db)

	p := getTestParcel()

	id, err := store.Add(p)
	require.NoError(t, err)

	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	got, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, got.Status)
}

func TestGetByClient(t *testing.T) {
	db := getDB(t)
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}

	client := randRange.Intn(10_000_000)

	for i := range parcels {
		parcels[i].Client = client
	}

	parcelMap := map[int]Parcel{}

	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.NotZero(t, id)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	stored, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, stored, len(parcels))

	// check values
	for _, p := range stored {
		exp, ok := parcelMap[p.Number]
		require.True(t, ok)

		require.Equal(t, exp.Client, p.Client)
		require.Equal(t, exp.Status, p.Status)
		require.Equal(t, exp.Address, p.Address)
		require.Equal(t, exp.CreatedAt, p.CreatedAt)
	}
}

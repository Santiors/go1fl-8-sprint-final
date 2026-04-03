package main

import (
	"database/sql"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

func setupDB(t *testing.T) *sql.DB {
	t.Helper()
	_, testFile, _, ok := runtime.Caller(0)
	require.True(t, ok)
	dbPath := filepath.Join(filepath.Dir(testFile), "demo.db")
	db, err := sql.Open("sqlite", dbPath)
	require.NoError(t, err)
	require.NoError(t, db.Ping())
	return db
}

func Test_SelectClient_WhenOk(t *testing.T) {
	db := setupDB(t)
	defer db.Close()

	clientID := 1

	cl, err := selectClient(db, clientID)
	require.NoError(t, err)

	assert.Equal(t, clientID, cl.ID)
	assert.NotEmpty(t, cl.FIO)
	assert.NotEmpty(t, cl.Login)
	assert.NotEmpty(t, cl.Birthday)
	assert.NotEmpty(t, cl.Email)
}

func Test_SelectClient_WhenNoClient(t *testing.T) {
	db := setupDB(t)
	defer db.Close()

	clientID := -1

	cl, err := selectClient(db, clientID)
	require.Error(t, err)
	require.ErrorIs(t, err, sql.ErrNoRows)

	assert.Zero(t, cl.ID)
	assert.Empty(t, cl.FIO)
	assert.Empty(t, cl.Login)
	assert.Empty(t, cl.Birthday)
	assert.Empty(t, cl.Email)
}

func Test_InsertClient_ThenSelectAndCheck(t *testing.T) {
	db := setupDB(t)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)
	require.NoError(t, err)
	require.NotZero(t, id)

	cl.ID = id

	selected, err := selectClient(db, id)
	require.NoError(t, err)

	assert.Equal(t, cl, selected)
}

func Test_InsertClient_DeleteClient_ThenCheck(t *testing.T) {
	db := setupDB(t)
	defer db.Close()

	cl := Client{
		FIO:      "Test",
		Login:    "Test",
		Birthday: "19700101",
		Email:    "mail@mail.com",
	}

	id, err := insertClient(db, cl)
	require.NoError(t, err)
	require.NotZero(t, id)

	cl.ID = id

	_, err = selectClient(db, id)
	require.NoError(t, err)

	err = deleteClient(db, id)
	require.NoError(t, err)

	_, err = selectClient(db, id)
	require.Error(t, err)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

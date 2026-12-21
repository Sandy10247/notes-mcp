package postgres

import "github.com/sandilya/notes-mcp/internal/constants"

const (
	returningColumns = constants.ColumnID + ", " +
		constants.ColumnTitle + ", " +
		constants.ColumnBody + ", " +
		constants.ColumnCreatedAt + ", " +
		constants.ColumnUpdatedAt

	insertNoteSQL = "INSERT INTO " + constants.TableNotes +
		" (" + constants.ColumnTitle + ", " + constants.ColumnBody + ") " +
		"VALUES ($1, $2) RETURNING " + returningColumns

	updateNoteSQL = "UPDATE " + constants.TableNotes + " SET " +
		constants.ColumnTitle + " = COALESCE($2, " + constants.ColumnTitle + "), " +
		constants.ColumnBody + " = COALESCE($3, " + constants.ColumnBody + "), " +
		constants.ColumnUpdatedAt + " = now() " +
		"WHERE " + constants.ColumnID + " = $1 RETURNING " + returningColumns

	listNotesSQL = "SELECT " + returningColumns +
		" FROM " + constants.TableNotes +
		" ORDER BY " + constants.ColumnUpdatedAt + " DESC, " + constants.ColumnID + " DESC " +
		"LIMIT $1 OFFSET $2"
)

// Package fitstest writes small FITS binary tables for reader tests and fixture
// generation. It is internal to Nilgai.
package fitstest

import (
	"io"

	"github.com/astrogo/fitsio"
)

// Write emits an empty primary HDU followed by a named binary table with the
// supplied columns and rows. Each row must be a pointer to a struct whose fits
// tags identify the columns.
func Write(out io.Writer, name string, columns []fitsio.Column,
	rows ...any) error {
	var each [][]any
	for _, row := range rows {
		each = append(each, []any{row})
	}
	return writeRows(out, name, columns, each)
}

// writeRows emits an empty primary HDU followed by a named binary table
// with the supplied columns, each row written from its arguments: one, a
// pointer to a struct, or a value for each column in order.
//
// In fitsio v0.3.0, Create, NewPrimaryHDU and a table's Close never return
// an error; their checks are kept for a version that does, and are named
// apart so each can be told from the rest.
func writeRows(out io.Writer, name string, columns []fitsio.Column,
	rows [][]any) error {
	file, noFile := fitsio.Create(out)
	if noFile != nil {
		return noFile
	}
	primary, noPrimary := fitsio.NewPrimaryHDU(nil)
	if noPrimary != nil {
		return noPrimary
	}
	if err := file.Write(primary); err != nil {
		return err
	}
	table, err := fitsio.NewTable(name, columns, fitsio.BINARY_TBL)
	if err != nil {
		return err
	}
	for _, each := range rows {
		if err := table.Write(each...); err != nil {
			return err
		}
	}
	if err := file.Write(table); err != nil {
		return err
	}
	if unclosed := table.Close(); unclosed != nil {
		return unclosed
	}
	return file.Close()
}

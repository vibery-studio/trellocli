package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"text/tabwriter"
)

type Format string

const (
	FormatJSON  Format = "json"
	FormatTable Format = "table"
	FormatID    Format = "id"
)

func Parse(s string) Format {
	switch strings.ToLower(s) {
	case "table":
		return FormatTable
	case "id", "ids":
		return FormatID
	default:
		return FormatJSON
	}
}

func Print(format Format, data any) error {
	return PrintTo(os.Stdout, format, data)
}

func PrintTo(w io.Writer, format Format, data any) error {
	switch format {
	case FormatTable:
		return printTable(w, data)
	case FormatID:
		return printIDs(w, data)
	default:
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(data)
	}
}

func printIDs(w io.Writer, data any) error {
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			id := fieldString(v.Index(i), "ID")
			if id != "" {
				fmt.Fprintln(w, id)
			}
		}
	case reflect.Struct:
		id := fieldString(v, "ID")
		if id != "" {
			fmt.Fprintln(w, id)
		}
	}
	return nil
}

func printTable(w io.Writer, data any) error {
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	defer tw.Flush()

	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		if v.Len() == 0 {
			return nil
		}
		elem := v.Index(0)
		if elem.Kind() == reflect.Ptr {
			elem = elem.Elem()
		}
		cols := tableCols(elem.Type())
		fmt.Fprintln(tw, strings.Join(cols, "\t"))
		for i := 0; i < v.Len(); i++ {
			row := tableRow(v.Index(i), cols)
			fmt.Fprintln(tw, strings.Join(row, "\t"))
		}
	case reflect.Struct:
		cols := tableCols(v.Type())
		fmt.Fprintln(tw, strings.Join(cols, "\t"))
		row := tableRow(v, cols)
		fmt.Fprintln(tw, strings.Join(row, "\t"))
	default:
		return json.NewEncoder(w).Encode(data)
	}
	return nil
}

func tableCols(t reflect.Type) []string {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	preferred := []string{"ID", "Name", "IDList", "IDBoard", "Due", "URL", "Color", "Username", "FullName"}
	present := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		present[t.Field(i).Name] = true
	}
	var cols []string
	for _, c := range preferred {
		if present[c] {
			cols = append(cols, c)
		}
	}
	return cols
}

func tableRow(v reflect.Value, cols []string) []string {
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	row := make([]string, len(cols))
	for i, c := range cols {
		row[i] = fieldString(v, c)
	}
	return row
}

func fieldString(v reflect.Value, name string) string {
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	f := v.FieldByName(name)
	if !f.IsValid() {
		return ""
	}
	switch f.Kind() {
	case reflect.String:
		return f.String()
	case reflect.Bool:
		if f.Bool() {
			return "true"
		}
		return "false"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprintf("%d", f.Int())
	case reflect.Float32, reflect.Float64:
		return fmt.Sprintf("%g", f.Float())
	case reflect.Slice:
		return fmt.Sprintf("%v", f.Interface())
	default:
		return fmt.Sprintf("%v", f.Interface())
	}
}

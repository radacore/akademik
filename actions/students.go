package actions

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

type StudentImportRow struct {
	LineNumber int    `json:"line_number"`
	NIM        string `json:"nim"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Error      string `json:"error,omitempty"`
}

type ImportSummary struct {
	TotalRows    int                `json:"total_rows"`
	CreatedCount int                `json:"created_count"`
	UpdatedCount int                `json:"updated_count"`
	FailedCount  int                `json:"failed_count"`
	Rows         []StudentImportRow `json:"rows"`
}

var validNIMRx = regexp.MustCompile(`^[A-Z0-9][A-Z0-9._-]{0,29}$`)

func NormalizeNIM(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

func IsValidNIM(nim string) bool {
	return validNIMRx.MatchString(nim)
}

func ParseStudentCSV(raw []byte) ([]StudentImportRow, error) {
	cleaned := bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	firstLine := string(cleaned)
	if idx := strings.IndexAny(firstLine, "\r\n"); idx >= 0 {
		firstLine = firstLine[:idx]
	}

	reader := csv.NewReader(bytes.NewReader(cleaned))
	if strings.Count(firstLine, ";") > strings.Count(firstLine, ",") {
		reader.Comma = ';'
	}
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	var rows []StudentImportRow
	nimCol, nameCol := 0, 1
	headerChecked := false
	lineNum := 0

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("format CSV tidak valid di baris %d: %w", lineNum+1, err)
		}
		lineNum++

		allEmpty := true
		for _, cell := range record {
			if strings.TrimSpace(cell) != "" {
				allEmpty = false
				break
			}
		}
		if allEmpty {
			continue
		}

		if !headerChecked {
			headerChecked = true
			if detectedNIM, detectedName, isHeader := detectHeaderColumns(record); isHeader {
				nimCol = detectedNIM
				nameCol = detectedName
				continue
			}
		}

		var nim, name string
		if nimCol < len(record) {
			nim = NormalizeNIM(record[nimCol])
		}
		if nameCol < len(record) {
			name = strings.TrimSpace(record[nameCol])
		}

		row := StudentImportRow{
			LineNumber: lineNum,
			NIM:        nim,
			Name:       name,
			Status:     "valid",
		}
		if nim == "" {
			row.Status = "error"
			row.Error = "NIM kosong"
		} else if name == "" {
			row.Status = "error"
			row.Error = "Nama lengkap kosong"
		} else if len(nim) > 30 {
			row.Status = "error"
			row.Error = "NIM melebihi 30 karakter"
		} else if !IsValidNIM(nim) {
			row.Status = "error"
			row.Error = "NIM hanya boleh huruf & angka tanpa spasi"
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func detectHeaderColumns(record []string) (nimIdx, nameIdx int, isHeader bool) {
	nimIdx, nameIdx = -1, -1
	for i, cell := range record {
		col := strings.ToLower(strings.TrimSpace(cell))
		switch col {
		case "nim", "npm", "nomor_induk", "student_id", "username":
			nimIdx = i
		case "nama", "name", "nama_lengkap", "full_name", "mahasiswa":
			nameIdx = i
		}
	}
	if nimIdx >= 0 && nameIdx >= 0 {
		return nimIdx, nameIdx, true
	}
	return 0, 1, false
}

func ImportStudentsToClassroom(
	ctx context.Context,
	classroomID int64,
	lecturerID int64,
	filename string,
	rows []StudentImportRow,
) (ImportSummary, error) {
	summary := ImportSummary{
		TotalRows: len(rows),
		Rows:      make([]StudentImportRow, 0, len(rows)),
	}

	seen := make(map[string]bool, len(rows))
	var failedDetails []StudentImportRow

	err := db.Transaction(ctx, func(tx context.Context) error {
		for _, row := range rows {
			if row.Status == "error" {
				summary.FailedCount++
				failedDetails = append(failedDetails, row)
				summary.Rows = append(summary.Rows, row)
				continue
			}

			normNIM := NormalizeNIM(row.NIM)
			key := normNIM
			if seen[key] {
				row.Status = "error"
				row.Error = "Duplikat NIM dalam file"
				summary.FailedCount++
				failedDetails = append(failedDetails, row)
				summary.Rows = append(summary.Rows, row)
				continue
			}
			seen[key] = true

			existing, findErr := model.Query[models.User]().WhereRaw("lower(username) = ?", strings.ToLower(normNIM)).First(tx)
			if findErr == nil {
				if existing.Role != models.RoleStudent {
					row.Status = "error"
					row.Error = "Username sudah dipakai akun dosen"
					summary.FailedCount++
					failedDetails = append(failedDetails, row)
					summary.Rows = append(summary.Rows, row)
					continue
				}
				cid := classroomID
				nimVal := normNIM
				existing.ClassroomID = &cid
				existing.Username = normNIM
				existing.NIM = &nimVal
				existing.Name = row.Name
				existing.IsActive = true
				if err := model.Save(tx, &existing); err != nil {
					return err
				}
				row.Status = "updated"
				summary.UpdatedCount++
				summary.Rows = append(summary.Rows, row)
				continue
			}

			hashed, err := hash.Make(tx, normNIM)
			if err != nil {
				return err
			}
			cid := classroomID
			nimVal := normNIM
			user := models.User{
				ClassroomID:        &cid,
				Username:           key,
				NIM:                &nimVal,
				Name:               row.Name,
				Password:           hashed,
				Role:               models.RoleStudent,
				MustChangePassword: true,
				IsActive:           true,
			}
			if err := model.Create(tx, &user); err != nil {
				return err
			}
			row.Status = "created"
			summary.CreatedCount++
			summary.Rows = append(summary.Rows, row)
		}

		errJSON, _ := json.Marshal(failedDetails)
		logEntry := models.ImportLog{
			ClassroomID:  classroomID,
			ImportedBy:   lecturerID,
			Filename:     filename,
			TotalRows:    int32(summary.TotalRows),
			CreatedCount: int32(summary.CreatedCount),
			UpdatedCount: int32(summary.UpdatedCount),
			FailedCount:  int32(summary.FailedCount),
			ErrorDetails: string(errJSON),
		}
		return model.Create(tx, &logEntry)
	})

	if err != nil {
		return summary, fmt.Errorf("import students: %w", err)
	}
	return summary, nil
}

package shared

import (
	"strings"
	"testing"

	"github.com/hashicorp/go-hclog"
)

// taggedModel has json names that differ from its columns and a signed id,
// like models moved over from gorm.
type taggedModel struct {
	ID        int    `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	ReceiptId uint   `json:"receiptId" gorm:"column:receipt_id"`
	DeviceId  string `json:"deviceId" gorm:"size:50;column:device_id"`
}

func (taggedModel) TableName() string { return "example_receipts" }

func taggedRows() []map[string]interface{} {
	return []map[string]interface{}{{"id": int64(41), "receipt_id": int64(7), "device_id": "A1"}}
}

// Both DBv2 implementations read a row into the same model the same way: the
// in-process one (plugin tests) must not differ from the one plugins run on.
func TestDBv2ReadsByColumnNotJSONName(t *testing.T) {
	for name, open := range map[string]func(host DB) DBv2{
		"over RPC":   func(host DB) DBv2 { return newDBv2OverRPC(t, host) },
		"in process": func(host DB) DBv2 { return NewDBv2(host, hclog.NewNullLogger()) },
	} {
		host := &recordingHostDB{rows: taggedRows()}
		db := open(host)

		var one taggedModel
		if res := db.Model(taggedModel{}).Where("receipt_id = ?", 7).Find(&one); res.Error != nil {
			t.Fatalf("%s: find: %v", name, res.Error)
		}
		if one.ID != 41 || one.ReceiptId != 7 || one.DeviceId != "A1" {
			t.Errorf("%s: row not read into the model: %+v", name, one)
		}

		if res := db.Model(taggedModel{}).Delete(&taggedModel{ID: 5}); res.Error != nil {
			t.Fatalf("%s: delete: %v", name, res.Error)
		}
		last := len(host.statements) - 1
		if !strings.HasPrefix(host.statements[last], "DELETE FROM example_receipts WHERE") || len(host.args[last]) != 1 {
			t.Errorf("%s: delete: %s %v", name, host.statements[last], host.args[last])
		}
	}
}

// A select that aliases columns to the json names keeps working in process.
func TestDBv2InProcessKeepsAliasedNames(t *testing.T) {
	host := &recordingHostDB{rows: []map[string]interface{}{{"receiptId": int64(9), "deviceId": "B2"}}}
	var one taggedModel
	if res := NewDBv2(host, hclog.NewNullLogger()).Table("example_receipts").Find(&one); res.Error != nil || one.ReceiptId != 9 || one.DeviceId != "B2" {
		t.Fatalf("aliased row: %+v %v", one, res.Error)
	}
}

// gorm code often passes &model where model is already a pointer. That must
// insert the model, not an empty row.
func TestDBv2CreateFollowsPointers(t *testing.T) {
	host := &recordingHostDB{}
	db := newDBv2OverRPC(t, host)

	model := &taggedModel{ReceiptId: 9, DeviceId: "A1"}
	if res := db.Model(taggedModel{}).Create(&model); res.Error != nil {
		t.Fatal(res.Error)
	}
	insert := host.statements[len(host.statements)-1]
	if !strings.Contains(insert, "receipt_id") || !strings.Contains(insert, "device_id") || len(host.args[len(host.args)-1]) != 2 {
		t.Fatalf("insert: %s %v", insert, host.args[len(host.args)-1])
	}
	if model.ID != 41 {
		t.Fatalf("create must set the id, got %d", model.ID)
	}
}

// Nothing to insert is an error, never a row of defaults.
func TestDBv2CreateRefusesEmptyValue(t *testing.T) {
	var missing *taggedModel
	for name, value := range map[string]interface{}{"nil": nil, "nil pointer": missing, "not a struct": 5} {
		host := &recordingHostDB{}
		if res := newDBv2OverRPC(t, host).Table("example_receipts").Create(value); res.Error == nil || len(host.statements) != 0 {
			t.Errorf("%s: error %v, statements %v", name, res.Error, host.statements)
		}
	}
}

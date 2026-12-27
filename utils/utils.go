package dcenter_utils

import (
	"encoding/json"
	"net/http"
	"reflect"

	"gorm.io/gorm"
)

func WriteCustomError(w http.ResponseWriter, status int, msg string, details string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":   msg,
		"details": details,
	})
}

// garante no hook que o valor é o novo
// https://chatgpt.com/share/69c2b5e6-39d8-8012-8708-3677395de7df
// 'field' nome do campo na struct
// 'column' nome do campo no banco de dados
// Retorna o valor atualizado
func GetNewValue[T any](tx *gorm.DB, propertyName string, dbColumnName string, fallback T) T {
	// Se o campo foi alterado no update
	if tx.Statement.Changed(propertyName) {

		// Caso 1: update com map
		if m, ok := tx.Statement.Dest.(map[string]interface{}); ok {
			if v, exists := m[dbColumnName]; exists {
				if cast, ok := v.(T); ok {
					return cast
				}

				// https://chatgpt.com/share/6a301b34-d690-83e9-ba7b-7e197227d7dd
				// quando o T é nullable, o cast falha e esse trecho resolve o problema
				// begin...
				var zero T

				targetType := reflect.TypeOf(zero)
				valueType := reflect.TypeOf(v)

				if targetType.Kind() == reflect.Ptr &&
					valueType.AssignableTo(targetType.Elem()) {

					ptr := reflect.New(targetType.Elem())
					ptr.Elem().Set(reflect.ValueOf(v))

					return ptr.Interface().(T)
				}
				// ...end
			}
		}

		// Caso 2: update com struct
		// aqui o GORM já aplicou no struct (normalmente)
		if tx.Statement.ReflectValue.IsValid() {
			f := tx.Statement.ReflectValue.FieldByName(propertyName)
			if f.IsValid() {
				if val, ok := f.Interface().(T); ok {
					return val
				}
			}
		}
	}

	return fallback
}

func SetNewValue[T any](
	tx *gorm.DB,
	propertyName string,
	dbColumnName string,
	value any,
	instance *T,
) {
	if instance == nil {
		return
	}

	v := reflect.ValueOf(instance).Elem()

	if v.Kind() != reflect.Struct {
		return
	}

	field := v.FieldByName(propertyName)

	if !field.IsValid() || !field.CanSet() {
		return
	}

	newValue := reflect.ValueOf(value)

	if !newValue.IsValid() {
		field.Set(reflect.Zero(field.Type()))
	} else if newValue.Type().AssignableTo(field.Type()) {
		field.Set(newValue)
	} else if newValue.Type().ConvertibleTo(field.Type()) {
		field.Set(newValue.Convert(field.Type()))
	} else {
		return
	}

	// https://chatgpt.com/share/69bafc23-1fc0-8012-b698-21bc6dfa46c2
	// quando se usa err = db.Model(&class).Updates(map[string]interface{}{ "course_snapshot": "somevalue", })
	// o gorm nao substitui o valor do snapshot no statement e o sql gerado nao muda mais
	// por isso a atribuicao redundante
	//
	// precisa do teste da operacao porque se o update for por struct da erro de invalid dbtype
	// o teste antes era feito pelo operation_kind mas testar se o dest é map é suficiente
	// https://chatgpt.com/share/69c3f89c-ade8-83e9-af2b-08753580af92
	// if v, ok := tx.Get("operation_kind"); ok {
	// 	op := v.(school_db.DBOperation)

	// 	if op == school_db.DBOpUpdateColumns ||
	// 		op == school_db.DBOpUpdateSingleColumn ||
	// 		op == school_db.DBOpUpdatesMap {
	// 		tx.Statement.SetColumn("CourseSnapshot", snapshot)
	// 	}
	// }
	if _, isMap := tx.Statement.Dest.(map[string]interface{}); isMap {
		tx.Statement.SetColumn(dbColumnName, value)
	}
}

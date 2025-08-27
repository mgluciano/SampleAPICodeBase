package api

import (
    "fmt"
    "encoding/json"
    "net/http"
    "bytes"
    "encoding/csv"
)

// func JSONMarshal(t interface{}) ([]byte, error) {
//     buffer := &bytes.Buffer{}
//     encoder := json.NewEncoder(buffer)
//     encoder.SetEscapeHTML(false)
//     err := encoder.Encode(t)
//     return buffer.Bytes(), err
// }

func WriteJSONResponse(w http.ResponseWriter, success bool, message string, v interface{}) {
    result := make(map[string]interface{})
    result["success"] = success
    result["message"] = message
    result["data"] = v
    jsonBytes, err := json.Marshal(result)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
    w.Header().Set("Content-Type", "application/json")
      w.Write(jsonBytes)
}

func JSONResponse(w http.ResponseWriter, data interface{}, err error) {
    if err != nil {
        WriteJSONResponse(w, false, err.Error(), data)
        return
    }
    WriteJSONResponse(w, true, "", data)
}

func TextResponse(w http.ResponseWriter, data interface{}, err error) {
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.Write([]byte(fmt.Sprint(data)))
}


func CsvResponse(w http.ResponseWriter, rows [][]string, filename string, err error) {
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    // if t, ok := rows.([][]string); !ok {
    //     http.Error(w, errors.New("Invalid result type"), http.StatusInternalServerError)
    //     return
    // }

    b := &bytes.Buffer{} // creates IO Writer
    wr := csv.NewWriter(b) // creates a csv writer that uses the io buffer.
    for _, row := range rows{
        wr.Write(row)
    }
    wr.Flush()

    w.Header().Set("Content-Type", "text/csv")
    if len(filename) > 0 {
        w.Header().Set("Content-Disposition", "attachment;filename="+filename)
    }
	w.Write(b.Bytes())
}


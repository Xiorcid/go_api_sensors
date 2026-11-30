package main

import (
        "encoding/json"
        "fmt"
        "net/http"
        "database/sql"
        _ "github.com/go-sql-driver/mysql"

)

type sensor struct {
        Light       float64 `json:"light"`
        Temperature float64 `json:"temperature"`
        Humidity    float64 `json:"humidity"`
}

type sensor_item struct{
        Light       float64 `json:"light"`
        Temperature float64 `json:"temperature"`
        Humidity    float64 `json:"humidity"`
        Timestamp   string  `json:"tst"` 
}


var db *sql.DB
func test(rw http.ResponseWriter, req *http.Request) {
        decoder := json.NewDecoder(req.Body)
        var t sensor
        err := decoder.Decode(&t)
        if err != nil {
                panic(err)
        }
        _, err = db.Exec("INSERT INTO sensor(hum, temp, light) VALUES (?, ?, ?)", t.Humidity, t.Temperature, t.Light)
        if err != nil{
                fmt.Println(err)
        }
        fmt.Println(t.Light, t.Temperature, t.Humidity)
}

func get_data(w http.ResponseWriter, r *http.Request){
                var start, end string
                found := r.URL.Query().Get("start")
                if found != "" {
        		start = found
        	} else {
        		start = "" // TODO: FIRST VALUE
        	}

                found = r.URL.Query().Get("end")
                if found != "" {
        		end = found
        	} else {
        		end = "" // TODO: NOW
        	}

                fmt.Println(start)
                fmt.Println(end)
        
                    rows, err := db.Query(
                        "SELECT timestamp, temp, hum, light FROM sensor WHERE timestamp BETWEEN ? AND ?",
                        start, end,
                    )
                    if err != nil {
                        http.Error(w, err.Error(), http.StatusInternalServerError)
                        return
                    }
                 defer rows.Close()
                fmt.Fprint(w, "{")
                    for rows.Next() {
                        var timestamp string
                        var temp, hum, light float64

                        var t sensor_item
                
                        err := rows.Scan(&timestamp, &temp, &hum, &light)
                        if err != nil {
                            http.Error(w, err.Error(), http.StatusInternalServerError)
                            return
                        }
                    t.Timestamp = timestamp
                    t.Temperature = temp
                    t.Humidity = hum
                    t.Light = light

                        encoder := json.NewEncoder(w)
                        err = encoder.Encode(&t)
                        if err != nil {
                                panic(err)
                        }
                            fmt.Fprint(w, ",")
                    }
                fmt.Fprint(w, "}")
                    if err := rows.Err(); err != nil {
                        http.Error(w, err.Error(), http.StatusInternalServerError)
                    }
        }

func main() {
var err error
        db, err = sql.Open("mysql", "root:root@tcp(10.152.33.110:3308)/mydb")
        if err != nil{
                fmt.Println("Error connecting db")
                return;
        }
        defer db.Close()
        _, err = db.Exec("CREATE TABLE IF NOT EXISTS sensor (id INT AUTO_INCREMENT PRIMARY KEY, hum FLOAT, temp FLOAT, light FLOAT,timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP);")
        if err != nil {
                fmt.Println(err)
        }

        fmt.Println("Starting server on port 5000...")
        http.HandleFunc("/sensor/data", test)
        http.HandleFunc("/sensor/get", get_data)
        fmt.Print(http.ListenAndServe(":5000", nil))
}

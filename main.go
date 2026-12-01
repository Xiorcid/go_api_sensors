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

type data_req struct{
        Start string `json:"start"`
        End string `json:end"`
}


type sensor_data struct{
        Timestamp   string  `json:"tst"` 
        Data sensor `json:"sensor"`
}

type response_sensor struct{
        Sensors []sensor_data `json:"sensors"`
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
        if r.Method == http.MethodGet {
               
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

        }else{
                 decoder := json.NewDecoder(req.Body)
                var dec data_req
                err := decoder.Decode(&dec)
                if err != nil {
                        panic(err)
                }
                start = dec.Start
                end = dec.End
                fmt.Println(start)
                fmt.Println(end)
        }
                            rows, err := db.Query(
                        "SELECT timestamp, temp, hum, light FROM sensor WHERE timestamp BETWEEN ? AND ?",
                        start, end,
                    )
                    if err != nil {
                        http.Error(w, err.Error(), http.StatusInternalServerError)
                        return
                    }

         var t sensor
        var j sensor_data
        var i []sensor_data
        encoder := json.NewEncoder(w)
                 defer rows.Close()
                    for rows.Next() {
                        var timestamp string
                        var temp, hum, light float64

                       
                
                        err := rows.Scan(&timestamp, &temp, &hum, &light)
                        if err != nil {
                            http.Error(w, err.Error(), http.StatusInternalServerError)
                            return
                        }
                    j.Timestamp = timestamp
                    t.Temperature = temp
                    t.Humidity = hum
                    t.Light = light
                        j.Data = t

                            i = append(i, j)
                    }
                                err = encoder.Encode(&i)
                        if err != nil {
                                panic(err)
                        }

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

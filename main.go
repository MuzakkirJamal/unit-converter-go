package main

import (
	"fmt"
	"html/template"
	"math"
	"net/http"
	"strconv"
	"time"
)

type Conversion struct {
	Input     string
	Output    string
	Formula   string
	Timestamp string
}

type PageData struct {
	Category string
	Value    string
	From     string
	To       string
	Result   string
	Formula  string
	Units    []string
	History  []Conversion
}

var history []Conversion

func main() {
	http.HandleFunc("/", converterHandler)
	println("Server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func converterHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{Category: "length"}

	// Handle category selection separately (GET request with ?category=)
	if r.Method == http.MethodGet {
		q := r.URL.Query()
		if q.Get("category") != "" {
			data.Category = q.Get("category")
		}
	}

	// Handle conversions or swap
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err == nil {
			category := r.FormValue("category")
			valueStr := r.FormValue("value")
			from := r.FormValue("from")
			to := r.FormValue("to")

			data.Category, data.Value, data.From, data.To = category, valueStr, from, to

			// Swap action
			if r.FormValue("swap") == "true" {
				data.From, data.To = to, from
			} else {
				// Perform conversion
				val, err := strconv.ParseFloat(valueStr, 64)
				if err == nil {
					var result float64
					var formula string
					switch category {
					case "length":
						result, formula = convertWithFormula(val, from, to, lengthToMeter, "m")
					case "weight":
						result, formula = convertWithFormula(val, from, to, weightToKg, "kg")
					case "temperature":
						result, formula = convertTemperature(val, from, to)
					case "time":
						result, formula = convertWithFormula(val, from, to, timeToSec, "s")
					case "speed":
						result, formula = convertWithFormula(val, from, to, speedToMS, "m/s")
					case "area":
						result, formula = convertWithFormula(val, from, to, areaToM2, "m²")
					case "volume":
						result, formula = convertWithFormula(val, from, to, volumeToL, "L")
					default:
						result = math.NaN()
					}
					data.Result = strconv.FormatFloat(result, 'f', 4, 64)
					data.Formula = formula

					// Save to history
					entry := Conversion{
						Input:     fmt.Sprintf("%s %s", strconv.FormatFloat(val, 'f', 2, 64), from),
						Output:    fmt.Sprintf("%s %s", data.Result, to),
						Formula:   formula,
						Timestamp: time.Now().Format("15:04:05"),
					}
					history = append([]Conversion{entry}, history...)
					if len(history) > 5 {
						history = history[:5]
					}
				} else {
					data.Result = "Invalid input"
				}
			}
		}
	}

	// Set units for category
	switch data.Category {
	case "length":
		data.Units = lengthUnits
	case "weight":
		data.Units = weightUnits
	case "temperature":
		data.Units = tempUnits
	case "time":
		data.Units = timeUnits
	case "speed":
		data.Units = speedUnits
	case "area":
		data.Units = areaUnits
	case "volume":
		data.Units = volumeUnits
	}

	// Default from/to
	if data.From == "" && len(data.Units) > 0 {
		data.From = data.Units[0]
	}
	if data.To == "" {
		if len(data.Units) > 1 {
			data.To = data.Units[1]
		} else {
			data.To = data.Units[0]
		}
	}

	data.History = history

	tmpl := template.Must(template.ParseFiles("index.html"))
	tmpl.Execute(w, data)
}

/* ------------ Units ------------ */
var lengthUnits = []string{"millimeter (mm)", "centimeter (cm)", "meter (m)", "kilometer (km)", "inch (in)", "foot (ft)", "yard (yd)", "mile (mi)"}
var weightUnits = []string{"milligram (mg)", "gram (g)", "kilogram (kg)", "ounce (oz)", "pound (lb)"}
var tempUnits = []string{"Celsius (°C)", "Fahrenheit (°F)", "Kelvin (K)"}
var timeUnits = []string{"second (s)", "minute (min)", "hour (h)", "day (d)"}
var speedUnits = []string{"meter/second (m/s)", "kilometer/hour (km/h)", "mile/hour (mph)"}
var areaUnits = []string{"square meter (m²)", "square kilometer (km²)", "acre (ac)", "hectare (ha)"}
var volumeUnits = []string{"milliliter (mL)", "liter (L)", "gallon (gal)", "pint (pt)"}

/* ------------ Conversion Maps ------------ */
var lengthToMeter = map[string]float64{
	"millimeter (mm)": 0.001, "centimeter (cm)": 0.01, "meter (m)": 1,
	"kilometer (km)": 1000, "inch (in)": 0.0254, "foot (ft)": 0.3048,
	"yard (yd)": 0.9144, "mile (mi)": 1609.34,
}
var weightToKg = map[string]float64{
	"milligram (mg)": 0.000001, "gram (g)": 0.001, "kilogram (kg)": 1,
	"ounce (oz)": 0.0283495, "pound (lb)": 0.453592,
}
var timeToSec = map[string]float64{
	"second (s)": 1, "minute (min)": 60, "hour (h)": 3600, "day (d)": 86400,
}
var speedToMS = map[string]float64{
	"meter/second (m/s)": 1, "kilometer/hour (km/h)": 0.277778, "mile/hour (mph)": 0.44704,
}
var areaToM2 = map[string]float64{
	"square meter (m²)": 1, "square kilometer (km²)": 1e6,
	"acre (ac)": 4046.86, "hectare (ha)": 10000,
}
var volumeToL = map[string]float64{
	"milliliter (mL)": 0.001, "liter (L)": 1, "gallon (gal)": 3.78541, "pint (pt)": 0.473176,
}

/* ------------ Conversion Helpers ------------ */
func convertWithFormula(val float64, from, to string, table map[string]float64, base string) (float64, string) {
	baseVal := val * table[from]
	result := baseVal / table[to]
	formula := fmt.Sprintf("%g %s → %g %s\n(%g × %g %s/%s) ÷ %g %s",
		val, from, result, to, val, table[from], base, from, table[to], base)
	return result, formula
}

func convertTemperature(val float64, from, to string) (float64, string) {
	var c float64
	var formula string
	switch from {
	case "Celsius (°C)":
		c = val
		formula = fmt.Sprintf("%g °C", val)
	case "Fahrenheit (°F)":
		c = (val - 32) * 5 / 9
		formula = fmt.Sprintf("(%g - 32) × 5/9 °C", val)
	case "Kelvin (K)":
		c = val - 273.15
		formula = fmt.Sprintf("%g - 273.15 °C", val)
	}
	var result float64
	switch to {
	case "Celsius (°C)":
		result = c
	case "Fahrenheit (°F)":
		result = c*9/5 + 32
		formula += " → (C × 9/5) + 32"
	case "Kelvin (K)":
		result = c + 273.15
		formula += " → C + 273.15"
	}
	return result, formula
}

/* ------------ End ------------ */

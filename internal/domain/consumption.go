package domain

import "time"

// Consumption representa un registro individual de consumo energético almacenado en la base de datos.
type Consumption struct {
	ID                  string    `db:"id"`
	MeterID             int64     `db:"meter_id"`
	ActiveEnergy        float64   `db:"active_energy"`
	ReactiveInductive   float64   `db:"reactive_inductive"`
	ReactiveCapacitive  float64   `db:"reactive_capacitive"`
	ExportedEnergy      float64   `db:"exported"`
	Timestamp           time.Time `db:"timestamp"`
}

// KindPeriod representa el tipo de periodo de agregación.
type KindPeriod string

const (
	KindPeriodDaily   KindPeriod = "daily"   //diario
	KindPeriodWeekly  KindPeriod = "weekly"  //semanal
	KindPeriodMonthly KindPeriod = "monthly" //mensual
)

// ConsumptionQuery contiene los parámetros para consultar datos de consumo.
type ConsumptionQuery struct {
	MeterIDs  []int64
	StartDate time.Time
	EndDate   time.Time
	Period    KindPeriod
}

// MeterConsumption contiene el consumo agregado de un solo medidor.
type MeterConsumption struct {
	MeterID            int64     `json:"meter_id"`
	Address            string    `json:"address"`
	Active             []float64 `json:"active"`
	ReactiveInductive  []float64 `json:"reactive_inductive"`
	ReactiveCapacitive []float64 `json:"reactive_capacitive"`
	Exported           []float64 `json:"exported"`
}

// ConsumptionResponse es la respuesta JSON final que retorna la API.
type ConsumptionResponse struct {
	Period    []string           `json:"period"`
	DataGraph []MeterConsumption `json:"data_graph"`
}

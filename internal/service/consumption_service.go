package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/bia-energy/consumption-service/internal/domain"
)

// ConsumptionService maneja la lógica de negocio para las consultas de consumo energético.
type ConsumptionService struct {
	repo    domain.ConsumptionRepository  // acceso a la base de datos
	address domain.AddressService         // acceso al servicio de direcciones
}

// NewConsumptionService crea un nuevo ConsumptionService con sus dependencias.
func NewConsumptionService(repo domain.ConsumptionRepository, address domain.AddressService) *ConsumptionService {
	return &ConsumptionService{repo: repo, address: address}
}

// GetConsumption obtiene y agrega los datos de consumo según los parámetros de la consulta.
func (s *ConsumptionService) GetConsumption(ctx context.Context, query domain.ConsumptionQuery) (*domain.ConsumptionResponse, error) {
	// 1. Obtiene los registros crudos de la base de datos
	records, err := s.repo.GetByMeterIDsAndDateRange(ctx, query.MeterIDs, query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener registros: %w", err)
	}

	// 2. Construye los periodos (buckets de tiempo) según el tipo solicitado
	periods := buildPeriods(query.StartDate, query.EndDate, query.Period)

	// 3. Agrupa los registros por ID de medidor
	byMeter := make(map[int64][]domain.Consumption)
	for _, r := range records {
		byMeter[r.MeterID] = append(byMeter[r.MeterID], r)
	}

	// 4. Para cada medidor, obtiene su dirección y agrega los consumos en los periodos
	dataGraph := make([]domain.MeterConsumption, 0, len(query.MeterIDs))
	for _, meterID := range query.MeterIDs {
		addr, err := s.address.GetAddressByMeterID(ctx, meterID)
		if err != nil {
			addr = "Dirección desconocida"
		}

		mc := domain.MeterConsumption{
			MeterID:            meterID,
			Address:            addr,
			Active:             make([]float64, len(periods)),
			ReactiveInductive:  make([]float64, len(periods)),
			ReactiveCapacitive: make([]float64, len(periods)),
			Exported:           make([]float64, len(periods)),
		}

		meterRecords := byMeter[meterID]
		aggregateIntoPeriods(meterRecords, periods, query.Period, &mc)
		dataGraph = append(dataGraph, mc)
	}

	// 5. Construye las etiquetas de los periodos para la respuesta
	periodLabels := make([]string, len(periods))
	for i, p := range periods {
		periodLabels[i] = p.label
	}

	return &domain.ConsumptionResponse{
		Period:    periodLabels,
		DataGraph: dataGraph,
	}, nil
}

// periodo representa un intervalo de tiempo con nombre (etiqueta), inicio y fin.
type period struct {
	label string
	start time.Time
	end   time.Time
}

// construirPeriodos genera la lista de intervalos de tiempo según el tipo de periodo.
func buildPeriods(start, end time.Time, kind domain.KindPeriod) []period {
	switch kind {
	case domain.KindPeriodDaily:
		return buildDailyPeriods(start, end)
	case domain.KindPeriodWeekly:
		return buildWeeklyPeriods(start, end)
	case domain.KindPeriodMonthly:
		return buildMonthlyPeriods(start, end)
	default:
		return buildDailyPeriods(start, end)
	}
}

// genera un periodo por cada día entre inicio y fin.
func buildDailyPeriods(start, end time.Time) []period {
	var periods []period
	cur := truncateToDay(start)
	endDay := truncateToDay(end)
	for !cur.After(endDay) {
		periods = append(periods, period{
			label: strings.ToUpper(cur.Format("Jan 2")),
			start: cur,
			end:   cur.Add(24*time.Hour - time.Second),
		})
		cur = cur.AddDate(0, 0, 1)
	}
	return periods
}

// genera un periodo por cada semana entre inicio y fin.
func buildWeeklyPeriods(start, end time.Time) []period {
	var periods []period
	cur := truncateToDay(start)
	for cur.Before(end) || cur.Equal(truncateToDay(end)) {
		weekEnd := cur.AddDate(0, 0, 6)
		if weekEnd.After(end) {
			weekEnd = truncateToDay(end)
		}
		label := fmt.Sprintf("%s - %s",
			strings.ToUpper(cur.Format("Jan 2")),
			strings.ToUpper(weekEnd.Format("Jan 2")),
		)
		periods = append(periods, period{
			label: label,
			start: cur,
			end:   weekEnd.Add(24*time.Hour - time.Second),
		})
		cur = cur.AddDate(0, 0, 7)
	}
	return periods
}

// genera un periodo por cada mes entre inicio y fin.
func buildMonthlyPeriods(start, end time.Time) []period {
	var periods []period
	cur := time.Date(start.Year(), start.Month(), 1, 0, 0, 0, 0, start.Location())
	endMonth := time.Date(end.Year(), end.Month(), 1, 0, 0, 0, 0, end.Location())
	for !cur.After(endMonth) {
		nextMonth := cur.AddDate(0, 1, 0)
		periods = append(periods, period{
			label: strings.ToUpper(cur.Format("Jan 2006")),
			start: cur,
			end:   nextMonth.Add(-time.Second),
		})
		cur = nextMonth
	}
	return periods
}

// suma los registros de consumo en el slot de periodo correcto.
func aggregateIntoPeriods(records []domain.Consumption, periods []period, kind domain.KindPeriod, mc *domain.MeterConsumption) {
	for _, rec := range records {
		idx := findPeriodIndex(rec.Timestamp, periods)
		if idx < 0 {
			continue
		}
		mc.Active[idx] += rec.ActiveEnergy
		mc.ReactiveInductive[idx] += rec.ReactiveInductive
		mc.ReactiveCapacitive[idx] += rec.ReactiveCapacitive
		mc.Exported[idx] += rec.ExportedEnergy
	}
}

// encontrarIndicePeriodo retorna el índice del periodo que contiene el timestamp dado.
// Retorna -1 si el timestamp no cae en ningún periodo.
func findPeriodIndex(t time.Time, periods []period) int {
	for i, p := range periods {
		if (t.Equal(p.start) || t.After(p.start)) && (t.Equal(p.end) || t.Before(p.end)) {
			return i
		}
	}
	return -1
}
// elimina la hora de un tiempo, dejando solo la fecha (00:00:00).

func truncateToDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

package postgres

import (
	"encoding/json"
	"fmt"

	"ms-consultaGeneral/internal/domain"

	"gorm.io/gorm"
)

type RadicadoRepository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *RadicadoRepository {
	return &RadicadoRepository{db: db}
}

func (r *RadicadoRepository) GetRadicados(page, size int, filters map[string]string) (*domain.RadicadosResponse, error) {
	var radicados []domain.Radicado
	var total int64

	query := r.db

	// Filtros de búsqueda general
	if dept, ok := filters["departamento"]; ok && dept != "" {
		query = query.Where("departamento->>'label' = ?", dept)
	}

	if muni, ok := filters["municipio"]; ok && muni != "" {
		query = query.Where("municipio->>'label' = ?", muni)
	}

	if estado, ok := filters["estado"]; ok && estado != "" {
		query = query.Where("estado = ?", estado)
	}

	// Filtros adicionales
	if radicado, ok := filters["radicado"]; ok && radicado != "" {
		query = query.Where("radicado_sgd_da ILIKE ?", "%"+radicado+"%")
	}

	if tipoDoc, ok := filters["tipoDocumento"]; ok && tipoDoc != "" {
		query = query.Where("tipo_documento = ?", tipoDoc)
	}

	if numDoc, ok := filters["numeroDocumento"]; ok && numDoc != "" {
		query = query.Where("numero_documento = ?", numDoc)
	}

	// Filtros de fecha exacta
	if fechaRad, ok := filters["fechaRadicacion"]; ok && fechaRad != "" {
		query = query.Where("DATE(fecha_radicacion) = ?", fechaRad)
	}

	if fechaNot, ok := filters["fechaNotificacion"]; ok && fechaNot != "" {
		query = query.Where("DATE(fecha_notificacion) = ?", fechaNot)
	}

	// Filtros de rango de fechas (usando fecha_radicacion)
	if fechaIni, ok := filters["fechaInicio"]; ok && fechaIni != "" {
		query = query.Where("fecha_radicacion >= ?", fechaIni+" 00:00:00")
	}

	if fechaFin, ok := filters["fechaFin"]; ok && fechaFin != "" {
		query = query.Where("fecha_radicacion <= ?", fechaFin+" 23:59:59")
	}

	// Contar total
	query.Model(&domain.Radicado{}).Count(&total)

	// Paginar y obtener resultados
	offset := (page - 1) * size
	if err := query.Offset(offset).Limit(size).Order("fecha_radicacion DESC").Find(&radicados).Error; err != nil {
		return nil, fmt.Errorf("failed to query radicados: %w", err)
	}

	totalPages := int((total + int64(size) - 1) / int64(size))

	return &domain.RadicadosResponse{
		Registros:  radicados,
		Total:      total,
		Page:       page,
		Size:       size,
		TotalPages: totalPages,
	}, nil
}

func (r *RadicadoRepository) GetRadicadoByID(radicadoID string) (*domain.Radicado, error) {
	var radicado domain.Radicado
	if err := r.db.Where("radicado_sgd_da = ?", radicadoID).First(&radicado).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to query radicado: %w", err)
	}
	return &radicado, nil
}

func (r *RadicadoRepository) GetDepartments() (*domain.DepartmentsResponse, error) {
	var radicados []domain.Radicado

	// Obtener todos los departamentos únicos
	if err := r.db.Select("DISTINCT departamento").Where("departamento IS NOT NULL").Find(&radicados).Error; err != nil {
		return nil, fmt.Errorf("failed to query departments: %w", err)
	}

	departmentsMap := make(map[string]bool)
	var departments []domain.Department

	for _, rad := range radicados {
		if rad.Departamento == nil {
			continue
		}

		var dept domain.Department
		if err := json.Unmarshal(rad.Departamento, &dept); err != nil {
			continue
		}

		key := dept.Value
		if !departmentsMap[key] {
			departmentsMap[key] = true
			departments = append(departments, dept)
		}
	}

	return &domain.DepartmentsResponse{
		Departamentos: departments,
	}, nil
}

func (r *RadicadoRepository) GetRadicadoTraceability(radicadoID string) ([]domain.RadicadoTraceability, error) {
	var traceability []domain.RadicadoTraceability

	if err := r.db.Where("radicado_sgd_da = ?", radicadoID).Order("fecha DESC").Find(&traceability).Error; err != nil {
		return nil, fmt.Errorf("failed to query traceability: %w", err)
	}

	return traceability, nil
}

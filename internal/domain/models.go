package domain

import (
	"encoding/json"
	"time"
)

// Radicado representa un radicado del Ministerio del Trabajo
type Radicado struct {
	ID                int64           `gorm:"primaryKey" json:"id"`
	RadicadoSgdDa     string          `gorm:"column:radicado_sgd_da;uniqueIndex" json:"radicadoSgdDa"`
	Coordinadora      json.RawMessage `gorm:"column:coordinadora;type:jsonb" json:"coordinadora"`
	CanalRadicacion   string          `gorm:"column:canal_radicacion" json:"canalRadicacion"`
	PuntoRadicacion   string          `gorm:"column:punto_radicacion" json:"puntoRadicacion"`
	FechaRadicacion   *time.Time      `gorm:"column:fecha_radicacion" json:"fechaRadicacion"`
	FechaNotificacion *time.Time      `gorm:"column:fecha_notificacion;type:date" json:"fechaNotificacion"`
	HoraNotificacion  string          `gorm:"column:hora_notificacion;type:time" json:"horaNotificacion"`
	EntidadRemitente  string          `gorm:"column:entidad_remitente" json:"entidadRemitente"`
	RadicadoRemitente string          `gorm:"column:radicado_remitente" json:"radicadoRemitente"`
	TiempoAsignado    string          `gorm:"column:tiempo_asignado" json:"tiempoAsignado"`
	TiempoPorVencer   string          `gorm:"column:tiempo_por_vencer" json:"tiempoPorVencer"`
	FechaVencimiento  *time.Time      `gorm:"column:fecha_vencimiento;type:date" json:"fechaVencimiento"`
	Departamento      json.RawMessage `gorm:"column:departamento;type:jsonb" json:"departamento"`
	Municipio         json.RawMessage `gorm:"column:municipio;type:jsonb" json:"municipio"`
	NombreAfectado    string          `gorm:"column:nombre_afectado" json:"nombreAfectado"`
	TipoDocumento     string          `gorm:"column:tipo_documento" json:"tipoDocumento"`
	NumeroDocumento   string          `gorm:"column:numero_documento" json:"numeroDocumento"`
	Estado            string          `gorm:"column:estado;index" json:"estado"`
	AccionLabel       string          `gorm:"column:accion_label" json:"accionLabel"`
	CreatedAt         time.Time       `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt         time.Time       `gorm:"column:updated_at" json:"updatedAt"`
}

// TableName especifica el nombre de la tabla en la BD
func (Radicado) TableName() string {
	return "radicados_ministerio"
}

// Department representa un departamento/región
type Department struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Municipality representa un municipio
type Municipality struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// RadicadosResponse es la respuesta paginada de radicados
type RadicadosResponse struct {
	Registros  []Radicado `json:"registros"`
	Total      int64      `json:"total"`
	Page       int        `json:"page"`
	Size       int        `json:"size"`
	TotalPages int        `json:"totalPages"`
}

// DepartmentsResponse es la respuesta con departamentos
type DepartmentsResponse struct {
	Departamentos []Department `json:"departamentos"`
}

// RadicadoTraceability representa la trazabilidad de un radicado
type RadicadoTraceability struct {
	ID            int64      `gorm:"primaryKey" json:"id"`
	RadicadoSgdDa string     `gorm:"column:radicado_sgd_da;index" json:"radicadoSgdDa"`
	Fecha         *time.Time `gorm:"column:fecha;index:,sort:desc" json:"fecha"`
	Estado        string     `gorm:"column:estado" json:"estado"`
	Detalle       string     `gorm:"column:detalle;type:text" json:"detalle"`
	CreatedAt     time.Time  `gorm:"column:created_at" json:"createdAt"`
}

// TableName especifica el nombre de la tabla en la BD
func (RadicadoTraceability) TableName() string {
	return "radicados_trazabilidad"
}

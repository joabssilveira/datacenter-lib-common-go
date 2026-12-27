package dcmodels

import (
	"encoding/json"
	"time"
)

type OutboxEventType string

// tipos de outbox_events
// subsistemas podem extender seus tipos
const (
	OutboxEventTypeUserCreated      OutboxEventType = "dc:user_created"      // notificando que foi criado
	OutboxEventTypeUserUpdated      OutboxEventType = "dc:user_updated"      // notificando que foi atualizado
	OutboxEventTypeWorkgroupCreated OutboxEventType = "dc:workgroup_created" // notificando que foi criado
	OutboxEventTypeWorkgroupUpdated OutboxEventType = "dc:workgroup_updated" // notificando que foi alterado
	OutboxEventTypeWorkgroupRemoved OutboxEventType = "dc:workgroup_removed" // notificando que foi removido
)

// payload de cada tipo que vai no campo "payload" do registro no banco da tabela outbox_events
// subsistemas podem extender seus payload de acordo com seus OutboxEventType

type OutboxEventPayloadUserCreated struct {
	Uuid      string `json:"uuid"`
	Validated bool   `json:"validated"`
}

type OutboxEventPayloadUserUpdated struct {
	Uuid              string `json:"uuid"`
	ValidatedAssigned bool   `json:"validatedAssigned"`
}

type OutboxEventPayloadWorkgroupCreated struct {
	Uuid      string `json:"uuid"`
	OwnerUuid string `json:"ownerUuid"`
	Name      string `json:"name"`
}

type OutboxEventPayloadWorkgroupUpdated struct {
	Uuid string `json:"uuid"`
	Name string `json:"name"`
}

type OutboxEventPayloadWorkgroupRemoved struct {
	Uuid string `json:"uuid"`
}

//

type OutboxEventStatus string

const (
	OutboxEventStatusValid    OutboxEventStatus = "valid"
	OutboxEventStatusCanceled OutboxEventStatus = "canceled"
)

// cada subsistema tem suas tabelas de outbox, definidas por sufixo e schema
// equivalente ao construtor de OutboxEventModel em datacenter-lib-server-ts
const (
	outboxSchemaDc = "dcenter"
	outboxSufixDc  = "dc"
)

func OutboxEventTableName(schema string, sufix string) string {
	return outboxTableName(schema, "outbox_events_"+sufix)
}

func OutboxEventListenerProcessTableName(schema string, sufix string) string {
	return outboxTableName(schema, "outbox_event_listener_processes_"+sufix)
}

func outboxTableName(schema string, table string) string {
	if schema == "" {
		return table
	}
	return schema + "." + table
}

// representa o registro na tabela outbox_events
// aqui nao ha necessidade de extender o tipo pelos subsistemas
// diferente do ts, no go nao é permitido ter um EventType e um Payload com multiplos tipos
// a integridade vai ficar comprometida mas é uma limitacao da linguagem
type OutboxEvent struct {
	ID                string                      `json:"id" gorm:"column:id;primaryKey"`
	IdempotencyKey    string                      `json:"idempotencyKey" gorm:"column:idempotency_key"`
	EventType         OutboxEventType             `json:"eventType" gorm:"column:event_type"`
	Payload           json.RawMessage             `json:"payload" gorm:"column:payload;type:jsonb;serializer:json"`
	Status            OutboxEventStatus           `json:"status" gorm:"column:status"`
	CreatedAt         time.Time                   `json:"createdAt" gorm:"column:created_at"`
	ListenerProcesses *OutboxEventListenerProcess `json:"listenerProcesses" gorm:"foreignKey:OutboxEventID;references:ID"`
}

// tabela do datacenter. pra subsistemas com outro sufixo/schema:
// db.Table(dcmodels.OutboxEventTableName("schema", "sufixo"))
func (OutboxEvent) TableName() string {
	return OutboxEventTableName(outboxSchemaDc, outboxSufixDc)
}

type OutboxEventListenerProcessStatus string

const (
	OutboxEventListenerProcessStatusProcessing = "processing"
	OutboxEventListenerProcessStatusProcessed  = "processed"
	OutboxEventListenerProcessStatusFailed     = "failed"
)

// representa a iteracao do agent em relacao ao outbox_events
// no bando fica na tabela outbox_event_listener_processes
type OutboxEventListenerProcess struct {
	ID            string       `json:"id" gorm:"column:id;primaryKey"`
	ListenerID    string       `json:"listenerId" gorm:"column:listener_id"`
	OutboxEventID string       `json:"outboxEventId" gorm:"column:outbox_event_id"`
	OutboxEvent   *OutboxEvent `json:"outboxEvent" gorm:"foreignKey:OutboxEventID;references:ID"`

	Status        OutboxEventListenerProcessStatus `json:"status" gorm:"column:status"`
	CreatedAt     time.Time                        `json:"createdAt" gorm:"column:created_at"`
	ProcessedAt   time.Time                        `json:"processedAt" gorm:"column:processed_at"`
	RetryCount    int64                            `json:"retryCount" gorm:"column:retry_count"`
	Message       string                           `json:"message" gorm:"column:message"`
	CorrelationID string                           `json:"correlationId" gorm:"column:correlation_id"`
	// ultima atividade do agent sobre o registro
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

// tabela do datacenter. pra subsistemas com outro sufixo/schema:
// db.Table(dcmodels.OutboxEventListenerProcessTableName("schema", "sufixo"))
func (OutboxEventListenerProcess) TableName() string {
	return OutboxEventListenerProcessTableName(outboxSchemaDc, outboxSufixDc)
}

// OutboxEventNotifyPayload é o conteúdo (pequeno, de propósito) enviado via pg_notify.
// Carregamos só id + event_type e buscamos a linha real na tabela outbox_events.
// Isso evita o limite de ~8000 bytes do NOTIFY e garante que sempre lemos o
// dado autoritativo (com status atualizado) direto da tabela, dentro de uma
// transação com FOR UPDATE SKIP LOCKED — importante se um dia houver mais de
// uma instância do agente rodando contra o mesmo banco.
//
// representa o payload que é enviado na notificacao do postgres
// é enviado pelo trigger na tabela outbox_events
// o agent consome essa notificacao e consulta o evento em outbox_events pelo id
type OutboxEventNotifyPayload struct {
	ID        string `json:"id"`
	EventType string `json:"event_type"`
}

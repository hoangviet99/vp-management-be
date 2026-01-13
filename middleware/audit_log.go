package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/hoangviet99/vp-management-be/contexts"
	"github.com/hoangviet99/vp-management-be/services/databaseService"
)

type Repo string

const (
	User                     Repo = "users"
	Role                     Repo = "roles"
	Permission               Repo = "permissions"
	ReceiveSchedule          Repo = "receive-schedules"
	ReceiveTransaction       Repo = "receive-transactions"
	TruckType                Repo = "truck-types"
	Site                     Repo = "sites"
	ShippingUnitPrice        Repo = "shipping-unit-prices"
	ShippingCarrier          Repo = "shipping-carriers"
	Place                    Repo = "places"
	Location                 Repo = "locations"
	Item                     Repo = "items"
	ItemCodeMapping          Repo = "item-code-mappings"
	ItemCategory             Repo = "item-categories"
	DepartureTime            Repo = "departure-times"
	Currency                 Repo = "currencies"
	Country                  Repo = "countries"
	BP                       Repo = "bps"
	Area                     Repo = "areas"
	Abbreviation             Repo = "abbreviations"
	DeliveryOrder            Repo = "delivery-orders"
	Department               Repo = "departments"
	FreightClosing           Repo = "freight-closing"
	FreightProposalUnitPrice Repo = "freight-proposal-unit-prices"
	FreightUnitPrice         Repo = "freight-unit-prices"
	ItemCodeCombination      Repo = "item-code-combinations"
	Shipper                  Repo = "shippers"
	ShippingDirectionMaster  Repo = "shipping-direction-masters"
	ShippingAssignment       Repo = "shipping-assignments"
	ShippingInstruction      Repo = "shipping-instructions"
	ShippingSchedule         Repo = "shipping-schedules"
	ShippingTransaction      Repo = "shipping-transactions"
)

type AuditLogRepo interface {
	FindOne(ctx context.Context, conditions map[string]interface{}) (map[string]interface{}, error)
}

type repoGetter func(svCtx *contexts.ServiceContext) AuditLogRepo

type repoAdapter[T any] struct {
	repo databaseService.Repository[T]
}

func (r *repoAdapter[T]) FindOne(ctx context.Context, conditions map[string]interface{}) (map[string]interface{}, error) {
	result, err := r.repo.FindOne(ctx, conditions, []string{})
	if err != nil {
		return nil, err
	}
	var resultMap = make(map[string]interface{})
	resultBytes, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(resultBytes, &resultMap)
	if err != nil {
		return nil, err
	}

	return resultMap, nil
}

type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	rw.body.Write(b)
	return rw.ResponseWriter.Write(b)
}

func (rw *responseWriter) WriteString(s string) (int, error) {
	rw.body.WriteString(s)
	return rw.ResponseWriter.WriteString(s)
}

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    Data   `json:"data"`
}
type Data struct {
	ID string `json:"id"`
}

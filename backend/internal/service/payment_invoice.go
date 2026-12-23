package service

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/invoicerequest"
	"github.com/Wei-Shaw/sub2api/ent/invoicerequestorder"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const (
	InvoiceStatusAwaitingPayment = "AWAITING_PAYMENT"
	InvoiceStatusPending         = "PENDING"
	InvoiceStatusDelivered       = "DELIVERED"
	invoiceCompanyNotice         = "随机商贸公司（实际开票公司以票面为准）"
)

type CreateInvoicePaymentContext struct {
	ClientIP  string
	IsMobile  bool
	SrcHost   string
	SrcURL    string
	ReturnURL string
}

type InvoiceSubmissionResult struct {
	Invoice InvoiceRequestResult `json:"invoice"`
	Payment *CreateOrderResponse `json:"payment"`
}

type AdminInvoiceRequest struct {
	*dbent.InvoiceRequest
	UserEmail string  `json:"user_email"`
	OrderIDs  []int64 `json:"order_ids"`
}

func (s *PaymentService) GetInvoiceEligibleOrders(ctx context.Context, userID int64) ([]InvoiceEligibleOrder, error) {
	// Release orders reserved by an invoice fee payment that has already reached
	// a terminal failure state, so users can submit a fresh request.
	stale, err := s.entClient.InvoiceRequest.Query().Where(
		invoicerequest.UserIDEQ(userID),
		invoicerequest.StatusEQ(InvoiceStatusAwaitingPayment),
		invoicerequest.PaymentOrderIDNotNil(),
	).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query stale invoice requests: %w", err)
	}
	for _, request := range stale {
		paymentOrder, getErr := s.entClient.PaymentOrder.Get(ctx, *request.PaymentOrderID)
		if getErr != nil || !psSliceContains([]string{OrderStatusCancelled, OrderStatusExpired, OrderStatusFailed}, paymentOrder.Status) {
			continue
		}
		_, _ = s.entClient.PaymentOrder.Update().Where(paymentorder.InvoiceRequestIDEQ(request.ID)).ClearInvoiceRequestID().Save(ctx)
		_ = s.entClient.InvoiceRequest.DeleteOneID(request.ID).Exec(ctx)
	}
	usedInts, err := s.entClient.InvoiceRequestOrder.Query().Select(invoicerequestorder.FieldPaymentOrderID).Ints(ctx)
	if err != nil {
		return nil, fmt.Errorf("query invoiced orders: %w", err)
	}
	used := make([]int64, 0, len(usedInts))
	for _, id := range usedInts {
		used = append(used, int64(id))
	}
	q := s.entClient.PaymentOrder.Query().Where(
		paymentorder.UserIDEQ(userID), paymentorder.StatusEQ(OrderStatusCompleted),
		paymentorder.RefundAmountEQ(0), paymentorder.PaymentTypeIn(payment.TypeAlipay, payment.TypeWxpay, payment.TypeAlipayDirect, payment.TypeWxpayDirect, payment.TypeEasyPay),
		paymentorder.OrderTypeNEQ(payment.OrderTypeInvoice),
	)
	if len(used) > 0 {
		q = q.Where(paymentorder.IDNotIn(used...))
	}
	orders, err := q.Order(dbent.Desc(paymentorder.FieldPaidAt)).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query invoice eligible orders: %w", err)
	}
	out := make([]InvoiceEligibleOrder, 0, len(orders))
	for _, o := range orders {
		paidAt := o.CreatedAt
		if o.PaidAt != nil {
			paidAt = *o.PaidAt
		}
		out = append(out, InvoiceEligibleOrder{ID: o.ID, OutTradeNo: o.OutTradeNo, Amount: o.Amount, PayAmount: o.PayAmount, PaidAt: paidAt})
	}
	return out, nil
}

func (s *PaymentService) CreateInvoiceRequest(ctx context.Context, userID int64, input InvoiceRequestInput, pc CreateInvoicePaymentContext) (*InvoiceSubmissionResult, error) {
	if len(input.OrderIDs) == 0 || len(input.OrderIDs) > 100 {
		return nil, infraerrors.BadRequest("INVALID_INVOICE_ORDERS", "select between 1 and 100 orders")
	}
	input.Title, input.TaxNumber, input.Email, input.Phone = strings.TrimSpace(input.Title), strings.TrimSpace(input.TaxNumber), strings.TrimSpace(input.Email), strings.TrimSpace(input.Phone)
	if input.Title == "" || input.TaxNumber == "" || input.Email == "" {
		return nil, infraerrors.BadRequest("INVALID_INVOICE_INFO", "invoice title, tax number and email are required")
	}
	ids := append([]int64(nil), input.OrderIDs...)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i := 1; i < len(ids); i++ {
		if ids[i] == ids[i-1] {
			return nil, infraerrors.BadRequest("INVALID_INVOICE_ORDERS", "duplicate order id")
		}
	}

	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	orders, err := tx.PaymentOrder.Query().Where(paymentorder.IDIn(ids...), paymentorder.UserIDEQ(userID)).ForUpdate().All(ctx)
	if err != nil || len(orders) != len(ids) {
		return nil, infraerrors.BadRequest("INVALID_INVOICE_ORDERS", "one or more orders are unavailable")
	}
	for _, o := range orders {
		if o.Status != OrderStatusCompleted || o.RefundAmount > 0 || o.OrderType == payment.OrderTypeInvoice || !psSliceContains([]string{payment.TypeAlipay, payment.TypeWxpay, payment.TypeAlipayDirect, payment.TypeWxpayDirect, payment.TypeEasyPay}, o.PaymentType) {
			return nil, infraerrors.BadRequest("INVOICE_ORDER_NOT_ELIGIBLE", "only completed, unrefunded CNY payment orders can be invoiced")
		}
	}
	exists, err := tx.InvoiceRequestOrder.Query().Where(invoicerequestorder.PaymentOrderIDIn(ids...)).Exist(ctx)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, infraerrors.Conflict("ORDER_ALREADY_INVOICED", "one or more orders already have an invoice request")
	}
	total := 0.0
	for _, o := range orders {
		total += o.PayAmount
	}
	total = math.Round(total*100) / 100
	rate := invoiceFeeRate(total)
	fee := math.Round(total*rate) / 100
	req, err := tx.InvoiceRequest.Create().SetUserID(userID).SetStatus(InvoiceStatusAwaitingPayment).SetTotalAmount(total).SetFeeRate(rate).SetFeeAmount(fee).SetInvoiceCompany(invoiceCompanyNotice).SetInvoiceItem(invoiceItemName).SetTitle(input.Title).SetTaxNumber(input.TaxNumber).SetEmail(input.Email).SetNillablePhone(psNilIfEmpty(input.Phone)).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create invoice request: %w", err)
	}
	builders := make([]*dbent.InvoiceRequestOrderCreate, 0, len(ids))
	for _, id := range ids {
		builders = append(builders, tx.InvoiceRequestOrder.Create().SetInvoiceRequestID(req.ID).SetPaymentOrderID(id))
	}
	if err := tx.InvoiceRequestOrder.CreateBulk(builders...).Exec(ctx); err != nil {
		return nil, infraerrors.Conflict("ORDER_ALREADY_INVOICED", "one or more orders already have an invoice request")
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}

	paymentResp, err := s.CreateOrder(ctx, CreateOrderRequest{UserID: userID, Amount: fee, PaymentType: input.PaymentType, OrderType: payment.OrderTypeInvoice, InvoiceRequestID: req.ID, ClientIP: pc.ClientIP, IsMobile: pc.IsMobile, SrcHost: pc.SrcHost, SrcURL: pc.SrcURL, ReturnURL: pc.ReturnURL})
	if err != nil {
		_, _ = s.entClient.PaymentOrder.Update().Where(paymentorder.InvoiceRequestIDEQ(req.ID)).ClearInvoiceRequestID().Save(ctx)
		_ = s.entClient.InvoiceRequest.DeleteOneID(req.ID).Exec(ctx)
		return nil, err
	}
	_, err = s.entClient.InvoiceRequest.UpdateOneID(req.ID).SetPaymentOrderID(paymentResp.OrderID).Save(ctx)
	if err != nil {
		return nil, err
	}
	return &InvoiceSubmissionResult{Invoice: InvoiceRequestResult{ID: req.ID, Status: req.Status, TotalAmount: total, FeeRate: rate, FeeAmount: fee, PayableAmount: fee, InvoiceCompany: invoiceCompanyNotice, InvoiceItem: invoiceItemName, OrderIDs: ids}, Payment: paymentResp}, nil
}

func (s *PaymentService) ExecuteInvoiceFulfillment(ctx context.Context, oid int64) error {
	o, err := s.entClient.PaymentOrder.Get(ctx, oid)
	if err != nil {
		return err
	}
	if o.Status == OrderStatusCompleted {
		return nil
	}
	if o.InvoiceRequestID == nil {
		return infraerrors.BadRequest("INVALID_INVOICE_ORDER", "invoice request missing")
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	count, err := tx.PaymentOrder.Update().Where(paymentorder.IDEQ(oid), paymentorder.StatusIn(OrderStatusPaid, OrderStatusFailed)).SetStatus(OrderStatusCompleted).SetCompletedAt(time.Now()).Save(ctx)
	if err != nil {
		return err
	}
	if count == 0 {
		return nil
	}
	if _, err = tx.InvoiceRequest.UpdateOneID(*o.InvoiceRequestID).SetStatus(InvoiceStatusPending).Save(ctx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *PaymentService) ListInvoiceRequests(ctx context.Context, status string, page, pageSize int) ([]AdminInvoiceRequest, int, error) {
	q := s.entClient.InvoiceRequest.Query()
	if status != "" {
		q = q.Where(invoicerequest.StatusEQ(status))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	ps, pg := applyPagination(pageSize, page)
	rows, err := q.Order(dbent.Desc(invoicerequest.FieldCreatedAt)).Limit(ps).Offset((pg - 1) * ps).All(ctx)
	if err != nil {
		return nil, 0, err
	}
	out := make([]AdminInvoiceRequest, 0, len(rows))
	for _, row := range rows {
		links, _ := s.entClient.InvoiceRequestOrder.Query().Where(invoicerequestorder.InvoiceRequestIDEQ(row.ID)).All(ctx)
		ids := make([]int64, 0, len(links))
		for _, l := range links {
			ids = append(ids, l.PaymentOrderID)
		}
		email := ""
		if u, e := s.userRepo.GetByID(ctx, row.UserID); e == nil && u != nil {
			email = u.Email
		}
		out = append(out, AdminInvoiceRequest{InvoiceRequest: row, UserEmail: email, OrderIDs: ids})
	}
	return out, total, nil
}

func (s *PaymentService) MarkInvoiceDelivered(ctx context.Context, id, adminID int64, note string) error {
	now := time.Now()
	count, err := s.entClient.InvoiceRequest.Update().Where(invoicerequest.IDEQ(id), invoicerequest.StatusEQ(InvoiceStatusPending)).SetStatus(InvoiceStatusDelivered).SetDeliveredAt(now).SetDeliveredBy(adminID).SetNillableAdminNote(psNilIfEmpty(strings.TrimSpace(note))).Save(ctx)
	if err != nil {
		return err
	}
	if count == 0 {
		return infraerrors.Conflict("INVALID_INVOICE_STATUS", "only pending invoice requests can be delivered")
	}
	return nil
}

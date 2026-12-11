package application

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"billing-service/domain"
)

func requireStatus(t *testing.T, err error, status int) {
	t.Helper()
	var svcErr *ServiceError
	if !errors.As(err, &svcErr) {
		t.Fatalf("expected *ServiceError with status %d, got %T: %v", status, err, err)
	}
	if svcErr.Status != status {
		t.Fatalf("status = %d (%s), want %d", svcErr.Status, svcErr.Message, status)
	}
}

func TestPriceItemsRoundsToCents(t *testing.T) {
	items := []domain.InvoiceItem{
		{Quantity: 1, UnitPrice: 0.1},
		{Quantity: 1, UnitPrice: 0.2},
		{Quantity: 3, UnitPrice: 19.999}, // rounds to 20.00 -> 60.00
	}
	total := priceItems(items)

	if got := domain.ToCents(total); got != 6030 {
		t.Fatalf("total = %v (%d cents), want 60.30", total, got)
	}
	if items[2].Amount != 60 {
		t.Fatalf("item amount = %v, want 60", items[2].Amount)
	}
}

func TestPaymentGuard(t *testing.T) {
	open := domain.Invoice{TotalAmount: 100, Status: "partial"}

	t.Run("cancelled invoice is a conflict", func(t *testing.T) {
		err := paymentGuard(10)(domain.Invoice{TotalAmount: 100, Status: "cancelled"}, 0)
		requireStatus(t, err, http.StatusConflict)
	})
	t.Run("paying exactly the remaining balance is allowed", func(t *testing.T) {
		if err := paymentGuard(40)(open, 60); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("float noise does not block an exact payment", func(t *testing.T) {
		// 0.1 + 0.2 != 0.3 in float64; cents comparison must still allow it.
		if err := paymentGuard(0.3)(domain.Invoice{TotalAmount: 0.1 + 0.2}, 0); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("one cent over the balance is rejected", func(t *testing.T) {
		requireStatus(t, paymentGuard(40.01)(open, 60), http.StatusBadRequest)
	})
}

// fakeInvoiceRepo implements domain.InvoiceRepository; only ApplyUpdate is
// used by UpdateInvoice. The embedded nil interface panics if anything else
// is called, which would flag an unexpected dependency.
type fakeInvoiceRepo struct {
	domain.InvoiceRepository
	invoice      domain.Invoice
	replaced     bool
	notFoundCall bool
}

func (f *fakeInvoiceRepo) ApplyUpdate(id uint, mutate domain.InvoiceMutator) (domain.Invoice, error) {
	if f.notFoundCall {
		return domain.Invoice{}, domain.ErrNotFound
	}
	inv := f.invoice // work on a copy, like a rolled-back transaction would
	replace, err := mutate(&inv)
	if err != nil {
		return domain.Invoice{}, err
	}
	f.replaced = replace
	f.invoice = inv
	return inv, nil
}

func TestUpdateInvoice(t *testing.T) {
	issue := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	base := domain.Invoice{ID: 1, IssueDate: issue, DueDate: issue.AddDate(0, 1, 0),
		TotalAmount: 100, PaidAmount: 60, Balance: 40, Status: "partial"}

	t.Run("editable fields change; items are repriced", func(t *testing.T) {
		repo := &fakeInvoiceRepo{invoice: base}
		svc := &InvoiceService{repo: repo}
		notes := "updated"
		items := []domain.InvoiceItem{{Quantity: 2, UnitPrice: 40}}

		got, err := svc.UpdateInvoice(1, domain.InvoiceUpdate{Notes: &notes, Items: &items})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Notes != "updated" || got.TotalAmount != 80 || !repo.replaced {
			t.Fatalf("got notes=%q total=%v replaced=%v", got.Notes, got.TotalAmount, repo.replaced)
		}
	})

	t.Run("total below amount already paid is a conflict", func(t *testing.T) {
		svc := &InvoiceService{repo: &fakeInvoiceRepo{invoice: base}}
		items := []domain.InvoiceItem{{Quantity: 1, UnitPrice: 59.99}}

		_, err := svc.UpdateInvoice(1, domain.InvoiceUpdate{Items: &items})
		requireStatus(t, err, http.StatusConflict)
	})

	t.Run("paid or cancelled invoices can't be edited", func(t *testing.T) {
		for _, status := range []string{"paid", "cancelled"} {
			inv := base
			inv.Status = status
			svc := &InvoiceService{repo: &fakeInvoiceRepo{invoice: inv}}
			notes := "x"
			_, err := svc.UpdateInvoice(1, domain.InvoiceUpdate{Notes: &notes})
			requireStatus(t, err, http.StatusConflict)
		}
	})

	t.Run("due date before issue date is a bad request", func(t *testing.T) {
		svc := &InvoiceService{repo: &fakeInvoiceRepo{invoice: base}}
		due := issue.AddDate(0, 0, -1)
		_, err := svc.UpdateInvoice(1, domain.InvoiceUpdate{DueDate: &due})
		requireStatus(t, err, http.StatusBadRequest)
	})

	t.Run("missing invoice is not found", func(t *testing.T) {
		svc := &InvoiceService{repo: &fakeInvoiceRepo{notFoundCall: true}}
		notes := "x"
		_, err := svc.UpdateInvoice(99, domain.InvoiceUpdate{Notes: &notes})
		requireStatus(t, err, http.StatusNotFound)
	})
}

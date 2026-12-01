package presets

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/qor5/web/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	h "github.com/theplant/htmlgo"
)

type menuOrderTestCustomer struct{ ID uint }
type menuOrderTestOrder struct{ ID uint }

func TestMenuOrderSearchBox_Rendered(t *testing.T) {
	pb := New()
	pb.Model(&menuOrderTestCustomer{}).Label("Customers")
	pb.Model(&menuOrderTestOrder{}).Label("Orders")
	pb.MenuOrder(
		pb.MenuGroup("E-Commerce").SubItems("menu-order-test-customers", "menu-order-test-orders").Icon("mdi-cart"),
	)

	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/admin", http.NoBody)}
	comp := pb.menuOrder.CreateMenus(ctx)

	var buf bytes.Buffer
	require.NoError(t, h.Fprint(&buf, comp, context.Background()))
	html := buf.String()

	assert.Contains(t, html, "menu-search-box", "search text field should be rendered")
	assert.Contains(t, html, "mdi-magnify", "search icon should be present")
	assert.Contains(t, html, "Search menu...", "default English placeholder should be rendered")
	assert.Contains(t, html, `data-menu-group='E-Commerce'`, "menu group should have data-menu-group attribute")
	assert.Contains(t, html, `data-menu-item='menu-order-test-customers'`, "menu item should have data-menu-item attribute")
	assert.Contains(t, html, `data-menu-item='menu-order-test-orders'`, "menu item should have data-menu-item attribute")
	assert.Contains(t, html, "locals.hiddenGroups", "menu group should bind hiddenGroups style")
	assert.Contains(t, html, "locals.hiddenItems", "menu item should bind hiddenItems style")
	assert.Contains(t, html, "window.gordpressMenuSearch", "gordpressMenuSearch handler should be bound")
	assert.Contains(t, html, `"labelEN":"Customers"`, "search index should contain English label")
	assert.Contains(t, html, `"groupEN":"E-Commerce"`, "search index should contain English group")
}

func TestMenuOrderSearchBox_CanBeDisabled(t *testing.T) {
	pb := New()
	pb.Model(&menuOrderTestCustomer{}).Label("Customers")
	pb.MenuOrder(
		pb.MenuGroup("E-Commerce").SubItems("menu-order-test-customers"),
	)
	pb.GetMenuOrder().SearchBox(false)

	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/admin", http.NoBody)}
	comp := pb.menuOrder.CreateMenus(ctx)

	var buf bytes.Buffer
	require.NoError(t, h.Fprint(&buf, comp, context.Background()))
	html := buf.String()

	assert.NotContains(t, html, "menu-search-box", "search text field should not be rendered when disabled")
}

type menuOrderTestHiddenContainer struct{ ID uint }
type menuOrderTestUnorderedModel struct{ ID uint }

func TestMenuOrder_NotInMenu_NotRenderedInUnordered(t *testing.T) {
	pb := New()
	pb.Model(&menuOrderTestCustomer{}).Label("Customers")
	pb.Model(&menuOrderTestHiddenContainer{}).Label("Hidden Container").InMenu(false)
	pb.Model(&menuOrderTestUnorderedModel{}).Label("Unordered Extra")
	pb.MenuOrder(
		pb.MenuGroup("E-Commerce").SubItems("menu-order-test-customers").Icon("mdi-cart"),
	)

	ctx := &web.EventContext{R: httptest.NewRequest("GET", "/admin", http.NoBody)}
	comp := pb.menuOrder.CreateMenus(ctx)

	var buf bytes.Buffer
	require.NoError(t, h.Fprint(&buf, comp, context.Background()))
	html := buf.String()

	assert.Contains(t, html, "Customers")
	assert.Contains(t, html, "Unordered Extra")
	assert.NotContains(t, html, "Hidden Container", "models marked InMenu(false) must not appear in unordered menus")
	assert.NotContains(t, html, "menu-order-test-hidden-containers", "hidden model URI must not be in menus or search index")
}

type menuOrderTestInvoiceError struct{}

func TestMenuOrder_ActiveSelectionPrefersQueryMatch(t *testing.T) {
	cases := []struct {
		name          string
		method        string
		target        string
		wantSelection string
		notSelection  string
	}{
		{
			name:          "GET filtered orders selects Invoice Errors",
			method:        http.MethodGet,
			target:        "/admin/orders?f_issues=orders-paid-without-invoice",
			wantSelection: `selection: ["Invoice Errors"]`,
			notSelection:  `selection: ["Orders"]`,
		},
		{
			name:          "POST reload filtered orders selects Invoice Errors",
			method:        http.MethodPost,
			target:        "/admin/orders?__execute_event__=__reload__&f_issues=orders-paid-without-invoice",
			wantSelection: `selection: ["Invoice Errors"]`,
			notSelection:  `selection: ["Orders"]`,
		},
		{
			name:          "GET filtered orders with extra filter selects Invoice Errors",
			method:        http.MethodGet,
			target:        "/admin/orders?f_issues=orders-paid-without-invoice&f_status=paid",
			wantSelection: `selection: ["Invoice Errors"]`,
			notSelection:  `selection: ["Orders"]`,
		},
		{
			name:          "GET plain orders selects Orders",
			method:        http.MethodGet,
			target:        "/admin/orders",
			wantSelection: `selection: ["Orders"]`,
			notSelection:  `selection: ["Invoice Errors"]`,
		},
		{
			name:          "GET orders with different issue filter selects Orders",
			method:        http.MethodGet,
			target:        "/admin/orders?f_issues=other-issue",
			wantSelection: `selection: ["Orders"]`,
			notSelection:  `selection: ["Invoice Errors"]`,
		},
		{
			name:          "GET order detail selects Orders",
			method:        http.MethodGet,
			target:        "/admin/orders/197245",
			wantSelection: `selection: ["Orders"]`,
			notSelection:  `selection: ["Invoice Errors"]`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for iter := 0; iter < 20; iter++ {
				pb := New().URIPrefix("/admin")
				pb.Model(&menuOrderTestOrder{}).URIName("orders").Label("Orders")
				pb.Model(&menuOrderTestInvoiceError{}).
					URIName("invoice-errors").
					Label("Invoice Errors").
					Link("/admin/orders?f_issues=orders-paid-without-invoice")
				pb.MenuOrder(
					pb.MenuGroup("E-Commerce").SubItems("orders", "invoice-errors").Icon("mdi-cart"),
				)

				ctx := &web.EventContext{R: httptest.NewRequest(tc.method, tc.target, http.NoBody)}
				comp := pb.menuOrder.CreateMenus(ctx)

				var buf bytes.Buffer
				require.NoError(t, h.Fprint(&buf, comp, context.Background()))
				html := buf.String()

				assert.Contains(t, html, tc.wantSelection)
				assert.Contains(t, html, `menuOpened: ["E-Commerce"]`)
				assert.NotContains(t, html, tc.notSelection)
			}
		})
	}
}

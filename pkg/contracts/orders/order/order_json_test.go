package order_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/cart"
	orderfulfilment "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/fulfilment"
	sales "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/commerce/commerce_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/packaging"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/packaging/packaging_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/party"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/temporal"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order/order_enums"
	ordershipping "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/shipping"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/payment/payment_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/wallet/wallet_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/classification/classification_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/product"
	supplyfulfilment "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/fulfilment"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/warehouse/warehouse_enums"
)

func TestOrderPickingUsesHistoryForActors(t *testing.T) {
	started := time.Date(2026, 10, 29, 9, 0, 0, 0, time.UTC)
	want := sales.Order{OrderNumber: "ORDER-1", FulfillmentStatus: order_enums.FulfillmentStatusPickingInProgress,
		PickingStartedAt: &started,
		History: []security.HistoryEntry{
			{OccurredAt: started, Type: "picking_started", ActorRef: security.ActorRef{ActorID: "staff-1"}},
		},
	}
	raw, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "picking_list") || strings.Contains(string(raw), "picking_printed_at") {
		t.Fatalf("retired picking state in order: %s", raw)
	}
	var got sales.Order
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.FulfillmentStatus != order_enums.FulfillmentStatusPickingInProgress || got.PickingStartedAt == nil || !got.PickingStartedAt.Equal(started) || len(got.History) != 1 || got.History[0].ActorID != "staff-1" {
		t.Fatalf("picking status or audit lost on round trip: %+v", got)
	}
}

func TestOrderJSONRoundTripWithHistory(t *testing.T) {
	occurredAt := time.Date(2026, 6, 17, 10, 20, 0, 0, time.UTC)
	order := sales.Order{
		ID:                "ord_1",
		OrderNumber:       "1001",
		Channel:           commerce_enums.OrderTypeOnline,
		Status:            order_enums.SalesOrderStatusPaid,
		PaymentStatus:     payment_enums.PaymentStatusPaid,
		PaymentMethod:     payment_enums.PaymentMethodCard,
		FulfillmentStatus: order_enums.FulfillmentStatusUnfulfilled,
		Customer: party.PartyRef{
			ID:    "cust_1",
			Name:  "Customer One",
			Email: "customer@example.com",
		},
		Subtotal:       money.Money{AmountMinor: 10000, Currency: "AUD"},
		DiscountAmount: money.Money{AmountMinor: 1000, Currency: "AUD"},
		ShippingAmount: money.Money{AmountMinor: 500, Currency: "AUD"},
		TaxAmount:      money.Money{AmountMinor: 864, Currency: "AUD"},
		Total:          money.Money{AmountMinor: 9500, Currency: "AUD"},
		History: []security.HistoryEntry{
			{
				OccurredAt: occurredAt,
				Type:       "status_change",
				Changes: []security.HistoryChange{
					{Field: "status", FromValue: "confirmed", ToValue: "paid"},
				},
			},
		},
	}

	payload, err := json.Marshal(order)
	if err != nil {
		t.Fatalf("marshal order: %v", err)
	}

	var decoded sales.Order
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal order: %v", err)
	}

	if decoded.Status != order_enums.SalesOrderStatusPaid || decoded.PaymentStatus != payment_enums.PaymentStatusPaid {
		t.Fatalf("status fields did not round-trip: %+v", decoded)
	}
	if decoded.Total.AmountMinor != 9500 || decoded.Total.Currency != "AUD" {
		t.Fatalf("total did not round-trip: %+v", decoded.Total)
	}
	if len(decoded.History) != 1 || decoded.History[0].Changes[0].ToValue != "paid" {
		t.Fatalf("history did not round-trip: %+v", decoded.History)
	}
}

func TestOrderJSONOmitsEmptyHistory(t *testing.T) {
	payload, err := json.Marshal(sales.Order{ID: "ord_1"})
	if err != nil {
		t.Fatalf("marshal order: %v", err)
	}
	if strings.Contains(string(payload), `"history"`) {
		t.Fatalf("empty history should be omitted, got %s", payload)
	}
}

func TestOrderJSONKeepsPromotionSavingsOptional(t *testing.T) {
	payload, err := json.Marshal(sales.Order{ID: "ord_1"})
	if err != nil {
		t.Fatalf("marshal order: %v", err)
	}
	if strings.Contains(string(payload), `"promotion_savings"`) {
		t.Fatalf("empty promotion savings should be omitted, got %s", payload)
	}

	var decoded sales.Order
	body := `{"id":"ord_1","promotion_savings":[{"promotion_id":"prm_1","promotion_revision":2,"promotion_kind":"bogo","line_id":"line_1","discount_amount":{"amount_minor":250,"currency":"AUD"}}]}`
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Fatalf("unmarshal order: %v", err)
	}
	if len(decoded.PromotionSavings) != 1 || decoded.PromotionSavings[0].LineID != "line_1" || decoded.PromotionSavings[0].DiscountAmount.AmountMinor != 250 {
		t.Fatalf("promotion savings changed: %+v", decoded.PromotionSavings)
	}
}

func TestOrderDeliveryAddressOverrideStaysSeparateFromCheckoutSnapshot(t *testing.T) {
	order := sales.Order{
		DeliveryAddress: &party.ContactAddress{Contact: &party.Recipient{Name: "Current destination"}},
		FulfilmentLocation: ordershipping.FulfilmentLocationSnapshot{
			DeliveryAddress: &party.ContactAddress{Contact: &party.Recipient{Name: "Checkout destination"}},
		},
	}

	payload, err := json.Marshal(order)
	if err != nil {
		t.Fatalf("marshal order addresses: %v", err)
	}
	var decoded sales.Order
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal order addresses: %v", err)
	}
	if decoded.DeliveryAddress == nil || decoded.DeliveryAddress.Contact == nil || decoded.DeliveryAddress.Contact.Name != "Current destination" {
		t.Fatalf("current delivery-address override did not round-trip: %+v", decoded.DeliveryAddress)
	}
	if decoded.FulfilmentLocation.DeliveryAddress == nil || decoded.FulfilmentLocation.DeliveryAddress.Contact == nil || decoded.FulfilmentLocation.DeliveryAddress.Contact.Name != "Checkout destination" {
		t.Fatalf("frozen checkout delivery address changed: %+v", decoded.FulfilmentLocation.DeliveryAddress)
	}
}

func TestLineItemsUsePackageComponentsAndRequireOrderItemID(t *testing.T) {
	cartPayload, err := json.Marshal(cart.CartItem{TotalBaseUnits: 1})
	if err != nil {
		t.Fatalf("marshal cart item: %v", err)
	}
	if strings.Contains(string(cartPayload), `"properties"`) {
		t.Fatalf("removed cart item properties remain: %s", cartPayload)
	}

	orderPayload, err := json.Marshal(sales.OrderItem{TotalBaseUnits: 1})
	if err != nil {
		t.Fatalf("marshal order item: %v", err)
	}
	if !strings.Contains(string(orderPayload), `"id":""`) {
		t.Fatalf("order item id must remain a required JSON key: %s", orderPayload)
	}
	for _, removed := range []string{`"properties"`, `"quantity"`, `"unit_price"`, `"carton_qty"`, `"carton_size"`} {
		if strings.Contains(string(cartPayload), removed) || strings.Contains(string(orderPayload), removed) {
			t.Fatalf("removed scalar order field %s remains: cart=%s order=%s", removed, cartPayload, orderPayload)
		}
	}
	for _, required := range []string{`"components"`, `"total_base_units":1`, `"substitution_policy"`} {
		if !strings.Contains(string(orderPayload), required) {
			t.Fatalf("package-aware order item missing %s: %s", required, orderPayload)
		}
	}
}

func TestCartAndOrderItemsFreezeDirectProductFacts(t *testing.T) {
	capturedAt := time.Date(2026, 8, 9, 4, 5, 6, 0, time.UTC)
	packageOption := product.ProductPackageOption{
		Code: "EACH", SKUCode: "A00001",
		HandlingUnit: packaging_enums.PackageHandlingUnitEach, UnitsPerPackage: 1,
		IsCanonical: true, IsActive: true, EffectiveFrom: capturedAt,
	}
	image := &security.ObjectMedia{Code: "media_1", URL: "https://cdn.example.test/products/A00001.png"}
	cartItem := cart.CartItem{
		SKUCode:              "A00001",
		ProductName:          "Washed potatoes",
		ProductImage:         image,
		ProductPackageOption: packageOption,
		CapturedAt:           capturedAt,
		Components:           []orderfulfilment.PricedPackageComponent{},
	}
	orderItem := sales.OrderItem{
		ID:                   "item_1",
		SKUCode:              "A00001",
		ProductName:          "Washed potatoes",
		ProductImage:         image,
		ProductPackageOption: packageOption,
		CapturedAt:           capturedAt,
		Components:           []orderfulfilment.PricedPackageComponent{},
	}

	for name, value := range map[string]any{"cart": cartItem, "order": orderItem} {
		t.Run(name, func(t *testing.T) {
			payload, err := json.Marshal(value)
			if err != nil {
				t.Fatalf("marshal %s item: %v", name, err)
			}
			var shape map[string]any
			if err := json.Unmarshal(payload, &shape); err != nil {
				t.Fatalf("unmarshal %s item: %v", name, err)
			}
			for _, key := range []string{"sku_code", "product_name", "product_image", "product_package_option", "captured_at"} {
				if _, ok := shape[key]; !ok {
					t.Fatalf("%s item missing %q: %s", name, key, payload)
				}
			}
			if _, ok := shape["product"]; ok {
				t.Fatalf("%s item retained product snapshot: %s", name, payload)
			}
		})
	}

	var decodedCart cart.CartItem
	cartPayload, err := json.Marshal(cartItem)
	if err != nil {
		t.Fatalf("marshal cart item: %v", err)
	}
	if err := json.Unmarshal(cartPayload, &decodedCart); err != nil {
		t.Fatalf("unmarshal cart item: %v", err)
	}
	if decodedCart.SKUCode != "A00001" || decodedCart.ProductImage == nil || decodedCart.ProductPackageOption.Code != "EACH" || !decodedCart.CapturedAt.Equal(capturedAt) {
		t.Fatalf("cart item lost frozen product facts: %+v", decodedCart)
	}

	var decodedOrder sales.OrderItem
	orderPayload, err := json.Marshal(orderItem)
	if err != nil {
		t.Fatalf("marshal order item: %v", err)
	}
	if err := json.Unmarshal(orderPayload, &decodedOrder); err != nil {
		t.Fatalf("unmarshal order item: %v", err)
	}
	if decodedOrder.SKUCode != "A00001" || decodedOrder.ProductImage == nil || decodedOrder.ProductPackageOption.Code != "EACH" || !decodedOrder.CapturedAt.Equal(capturedAt) {
		t.Fatalf("order item lost frozen product facts: %+v", decodedOrder)
	}
}

func TestOrderJSONRoundTripsPackingProgress(t *testing.T) {
	startedAt := time.Date(2026, 7, 9, 9, 30, 0, 0, time.UTC)
	updatedAt := startedAt.Add(15 * time.Minute)
	order := sales.Order{
		ID:                "ord_pack",
		OrderNumber:       "MAMA260709ABC123",
		FulfillmentStatus: order_enums.FulfillmentStatusPacking,
		Packing: &orderfulfilment.OrderPackingProgress{
			Status:    order_enums.FulfillmentStatusPacking,
			Operator:  "packer@example.test",
			StartedAt: &startedAt,
			UpdatedAt: &updatedAt,
			Lines: []supplyfulfilment.PackingLine{
				{
					ID:                   "pack_line_1",
					OrderItemID:          "item_1",
					SKUCode:              "A00001",
					ProductName:          "Washed potatoes",
					RequestedComposition: packaging.PackageCompositionSnapshot{TotalBaseUnits: 4},
					AllocatedComposition: packaging.PackageCompositionSnapshot{TotalBaseUnits: 4},
					PackedComposition:    packaging.PackageCompositionSnapshot{TotalBaseUnits: 3},
				},
			},
			Containers: []supplyfulfilment.OutboundContainerPlan{{ID: "container_1", ContainerCode: "OUT-1", StorageType: classification_enums.StorageAmbient, UpdatedAt: updatedAt}},
			Damages: []supplyfulfilment.PackingDamage{
				{
					ID:                  "damage_1",
					SKUCode:             "A00001",
					SourceBucketID:      "bucket_1",
					QualityAssessmentID: "qa_1",
					AffectedComposition: packaging.PackageCompositionSnapshot{TotalBaseUnits: 1},
					Handling:            warehouse_enums.PackingDamageShortShipRefund,
					CreatedAt:           updatedAt,
				},
			},
			Discrepancies: []supplyfulfilment.PackingDiscrepancy{
				{
					ID:                   "disc_1",
					OrderNumber:          "MAMA260709ABC123",
					SKUCode:              "A00001",
					Kind:                 warehouse_enums.PackingDiscrepancyKindShortage,
					RequestedComposition: packaging.PackageCompositionSnapshot{TotalBaseUnits: 4},
					ObservedComposition:  packaging.PackageCompositionSnapshot{TotalBaseUnits: 3},
					RecordedAt:           updatedAt,
				},
			},
		},
	}

	payload, err := json.Marshal(order)
	if err != nil {
		t.Fatalf("marshal order with packing progress: %v", err)
	}
	for _, key := range []string{`"packing"`, `"packed_composition"`, `"containers"`, `"discrepancies"`, `"started_at"`} {
		if !strings.Contains(string(payload), key) {
			t.Fatalf("order packing JSON missing %s: %s", key, payload)
		}
	}

	var decoded sales.Order
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal order with packing progress: %v", err)
	}
	if decoded.Packing == nil || len(decoded.Packing.Lines) != 1 || decoded.Packing.Lines[0].PackedComposition.TotalBaseUnits != 3 {
		t.Fatalf("packing progress did not round-trip: %+v", decoded.Packing)
	}
	if len(decoded.Packing.Containers) != 1 || decoded.Packing.Containers[0].ContainerCode != "OUT-1" {
		t.Fatalf("outbound containers did not round-trip: %+v", decoded.Packing.Containers)
	}
}

func TestCancelledFulfillmentStatusPreservesRecordedPhysicalFacts(t *testing.T) {
	packedAt := time.Date(2026, 9, 25, 10, 30, 0, 0, time.UTC)
	composition := packaging.PackageCompositionSnapshot{TotalBaseUnits: 2}
	order := sales.Order{
		OrderNumber:       "MAMA260925ABC123",
		FulfillmentStatus: order_enums.FulfillmentStatusCancelled,
		PackedAt:          &packedAt,
		ShippingPackages:  []packaging.PhysicalPackage{{Quantity: 1}},
		Items: []sales.OrderItem{{
			ID: "item_1", PackedComposition: composition,
		}},
		Packing: &orderfulfilment.OrderPackingProgress{
			Status:   order_enums.FulfillmentStatusCancelled,
			PackedAt: &packedAt,
			Lines: []supplyfulfilment.PackingLine{{
				ID: "packing_line_1", OrderItemID: "item_1", SKUCode: "A00001",
				PackedComposition: composition,
			}},
		},
	}

	raw, err := json.Marshal(order)
	if err != nil {
		t.Fatalf("marshal cancelled order: %v", err)
	}
	var decoded sales.Order
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal cancelled order: %v", err)
	}
	if decoded.FulfillmentStatus != order_enums.FulfillmentStatusCancelled || decoded.Packing == nil || decoded.Packing.Status != order_enums.FulfillmentStatusCancelled {
		t.Fatalf("cancelled fulfilment status did not round-trip: %+v", decoded)
	}
	if decoded.PackedAt == nil || !decoded.PackedAt.Equal(packedAt) || decoded.Packing.PackedAt == nil || !decoded.Packing.PackedAt.Equal(packedAt) {
		t.Fatalf("recorded packing time was erased: order=%+v packing=%+v", decoded.PackedAt, decoded.Packing.PackedAt)
	}
	if len(decoded.Items) != 1 || decoded.Items[0].PackedComposition.TotalBaseUnits != 2 {
		t.Fatalf("recorded item quantities were erased: %+v", decoded.Items)
	}
	if len(decoded.Packing.Lines) != 1 || decoded.Packing.Lines[0].PackedComposition.TotalBaseUnits != 2 || len(decoded.ShippingPackages) != 1 || decoded.ShippingPackages[0].Quantity != 1 {
		t.Fatalf("recorded packing or shipment package facts were erased: packing=%+v packages=%+v", decoded.Packing, decoded.ShippingPackages)
	}
}

func TestOrderJSONSnapshotsMembershipRedemptions(t *testing.T) {
	discount := money.Money{AmountMinor: 500, Currency: "AUD"}
	pointOccurredAt := time.Date(2026, 7, 30, 1, 2, 3, 0, time.UTC)
	rewardOccurredAt := pointOccurredAt.Add(time.Second)
	giftCardOccurredAt := pointOccurredAt.Add(3 * time.Second)
	order := sales.Order{
		ID:          "ord_points",
		OrderNumber: "1002",
		PointRedemption: &sales.PointRedemptionSnapshot{
			CustomerNumber: "RC-20260727-ABCDEF",
			ReservationID:  "res_1",
			LedgerEntryID:  "ledger_1",
			Points:         500,
			DiscountAmount: discount,
			OccurredAt:     &pointOccurredAt,
		},
		RewardRedemptions: []sales.RewardRedemptionSnapshot{
			{
				RewardRedemptionID: "reward_redemption_1",
				RewardCode:         "reward_1",
				CustomerNumber:     "RC-20260727-ABCDEF",
				RewardType:         wallet_enums.RewardTypeOrderDiscount,
				PointsSpent:        500,
				DiscountAmount:     &discount,
				OccurredAt:         &rewardOccurredAt,
			},
		},
		GiftCardRedemptions: []sales.GiftCardRedemptionSnapshot{
			{
				GiftCardCode:        "GC-1",
				AppliedAmount:       money.Money{AmountMinor: 2500, Currency: "AUD"},
				ReservationID:       "benefit_res_1",
				WalletTransactionID: "wallet_tx_1",
				OccurredAt:          &giftCardOccurredAt,
			},
		},
	}

	payload, err := json.Marshal(order)
	if err != nil {
		t.Fatalf("marshal order with membership redemptions: %v", err)
	}

	var got map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatalf("unmarshal order JSON: %v", err)
	}
	for _, key := range []string{"point_redemption", "reward_redemptions", "gift_card_redemptions"} {
		if _, ok := got[key]; !ok {
			t.Fatalf("order JSON missing %q: %s", key, payload)
		}
	}
	if _, ok := got["coupon_code"]; ok {
		t.Fatalf("membership redemption should not require coupon_code: %s", payload)
	}
	if !strings.Contains(string(payload), `"applied_amount"`) || !strings.Contains(string(payload), `"wallet_transaction_id":"wallet_tx_1"`) {
		t.Fatalf("wallet redemption snapshots are incomplete: %s", payload)
	}
	for _, timestamp := range []string{
		`"occurred_at":"2026-07-30T01:02:03Z"`,
		`"occurred_at":"2026-07-30T01:02:04Z"`,
		`"occurred_at":"2026-07-30T01:02:06Z"`,
	} {
		if !strings.Contains(string(payload), timestamp) {
			t.Fatalf("redemption commit timestamp missing %s: %s", timestamp, payload)
		}
	}
}

func TestOrderJSONKeepsProductionDateOptional(t *testing.T) {
	raw, err := json.Marshal(sales.Order{OrderNumber: "ORDER-1"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"production_date"`) {
		t.Fatalf("absent production date must be omitted: %s", raw)
	}
	productionDate := temporal.Date("2026-11-02")
	raw, err = json.Marshal(sales.Order{OrderNumber: "ORDER-2", ProductionDate: &productionDate})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"production_date":"2026-11-02"`) {
		t.Fatalf("production date wire shape changed: %s", raw)
	}
	var decoded sales.Order
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ProductionDate == nil || *decoded.ProductionDate != productionDate {
		t.Fatalf("production date did not round-trip: %+v", decoded.ProductionDate)
	}
}

func TestOrderJSONKeepsPlacedByStaffOptional(t *testing.T) {
	raw, err := json.Marshal(sales.Order{OrderNumber: "ORDER-1"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"placed_by_staff"`) {
		t.Fatalf("absent staff placement must be omitted: %s", raw)
	}
	raw, err = json.Marshal(sales.Order{OrderNumber: "ORDER-2", PlacedByStaff: &sales.PlacedByStaff{UserID: "staff-1"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"placed_by_staff":{"user_id":"staff-1"}`) {
		t.Fatalf("staff placement must omit an empty email: %s", raw)
	}
	raw, err = json.Marshal(sales.Order{OrderNumber: "ORDER-3", PlacedByStaff: &sales.PlacedByStaff{UserID: "staff-1", Email: "staff@example.com"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"placed_by_staff":{"user_id":"staff-1","email":"staff@example.com"}`) {
		t.Fatalf("staff placement wire shape changed: %s", raw)
	}
	var decoded sales.Order
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.PlacedByStaff == nil || *decoded.PlacedByStaff != (sales.PlacedByStaff{UserID: "staff-1", Email: "staff@example.com"}) {
		t.Fatalf("staff placement did not round-trip: %+v", decoded.PlacedByStaff)
	}
}

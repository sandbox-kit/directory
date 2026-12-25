package seed

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func insertProviders(ctx context.Context, db *mongo.Database, providers []Provider, catIDs catalogIDs) error {
	seenCompany := make(map[string]struct{})
	for _, p := range providers {
		slug := p.companySlug()
		if _, ok := seenCompany[slug]; !ok {
			now := time.Now().UTC()
			companyID := objectIDFromKey("company", slug)
			if _, err := db.Collection("companies").InsertOne(ctx, companyDoc(p, companyID, now)); err != nil {
				return fmt.Errorf("provider %s: insert company: %w", slug, err)
			}
			seenCompany[slug] = struct{}{}
		}
		if err := insertProvider(ctx, db, p, catIDs); err != nil {
			return fmt.Errorf("provider %s service %s: %w", slug, p.Service.Slug, err)
		}
	}
	return nil
}

func insertProvider(ctx context.Context, db *mongo.Database, p Provider, catIDs catalogIDs) error {
	meterIDs := catIDs.meters
	modelIDs := catIDs.models
	isolationIDs := catIDs.isolations
	now := time.Now().UTC()
	companySlug := p.companySlug()
	companyID := objectIDFromKey("company", companySlug)
	serviceID := objectIDFromKey("service", companySlug, p.Service.Slug)
	sheetID := objectIDFromKey("price_sheet", companySlug, p.Service.Slug)

	isoID, ok := isolationIDs[p.IsolationTagID]
	if !ok {
		return fmt.Errorf("isolation %q missing from catalog", p.IsolationTagID)
	}

	services := db.Collection("services")
	if _, err := services.InsertOne(ctx, serviceDoc(p, companyID, serviceID, isoID, now)); err != nil {
		return fmt.Errorf("insert service: %w", err)
	}

	modelObjIDs := make([]primitive.ObjectID, 0, len(p.PriceSheet.BillingModelSlugs))
	for _, slug := range p.PriceSheet.BillingModelSlugs {
		id, ok := modelIDs[slug]
		if !ok {
			return fmt.Errorf("billing model %q not in catalog", slug)
		}
		modelObjIDs = append(modelObjIDs, id)
	}

	sheets := db.Collection("service_price_sheets")
	if _, err := sheets.InsertOne(ctx, priceSheetDoc(p, serviceID, sheetID, modelObjIDs, now)); err != nil {
		return fmt.Errorf("insert price sheet: %w", err)
	}

	tierIDs := make(map[string]primitive.ObjectID)
	tierCol := db.Collection("price_tiers")
	for _, t := range p.Tiers {
		tierID := objectIDFromKey("tier", companySlug, p.Service.Slug, t.TierSlug)
		tierIDs[t.TierSlug] = tierID
		doc, err := tierDoc(t, sheetID, serviceID, tierID, meterIDs, now)
		if err != nil {
			return err
		}
		if _, err := tierCol.InsertOne(ctx, doc); err != nil {
			return fmt.Errorf("insert tier %s: %w", t.Name, err)
		}
	}

	meterCol := db.Collection("meter_prices")
	for i, mp := range p.MeterPrices {
		mid, ok := meterIDs[mp.BillingMeterSlug]
		if !ok {
			return fmt.Errorf("meter %q not in catalog", mp.BillingMeterSlug)
		}
		mpID := objectIDFromKey("meter_price", companySlug, p.Service.Slug, fmt.Sprint(i), mp.BillingMeterSlug, mp.Variant)
		if _, err := meterCol.InsertOne(ctx, meterPriceDoc(mp, sheetID, serviceID, mpID, mid, tierIDs, now)); err != nil {
			return fmt.Errorf("insert meter price: %w", err)
		}
	}
	return nil
}

func companyDoc(p Provider, id primitive.ObjectID, now time.Time) bson.M {
	doc := bson.M{
		"_id":         id,
		"name":        p.Company.Name,
		"slug":        p.Company.Slug,
		"description": p.Company.Description,
		"logo_url":    p.Company.LogoURL,
		"website_url": p.Company.WebsiteURL,
		"docs_url":    p.Company.DocsURL,
		"pricing_urls": p.Company.PricingURLs,
		"status":      p.Company.Status,
		"funding": bson.M{
			"is_bootstrapped": p.Company.Funding.IsBootstrapped,
			"round":           p.Company.Funding.Round,
		},
		"created_at": now,
		"updated_at": now,
	}
	if p.Company.Funding.FundingNotes != "" {
		doc["funding"].(bson.M)["funding_notes"] = p.Company.Funding.FundingNotes
	}
	return doc
}

func serviceDoc(p Provider, companyID, serviceID, isolationID primitive.ObjectID, now time.Time) bson.M {
	return bson.M{
		"_id":          serviceID,
		"company_id":   companyID,
		"isolation_id": isolationID,
		"name":         p.Service.Name,
		"slug":        p.Service.Slug,
		"description": p.Service.Description,
		"categories":  p.Service.Categories,
		"docs_url":    p.Service.DocsURL,
		"created_at":  now,
		"updated_at":  now,
	}
}

func priceSheetDoc(p Provider, serviceID, sheetID primitive.ObjectID, modelIDs []primitive.ObjectID, now time.Time) bson.M {
	ps := p.PriceSheet
	doc := bson.M{
		"_id":               sheetID,
		"service_id":        serviceID,
		"status":            "active",
		"currency":          ps.Currency,
		"summary":           ps.Summary,
		"billing_model_ids": modelIDs,
		"charge_basis":      ps.ChargeBasis,
		"lifecycle": bson.M{
			"session_style":        ps.Lifecycle.SessionStyle,
			"compute_while_idle":   ps.Lifecycle.ComputeWhileIdle,
			"compute_while_paused": ps.Lifecycle.ComputeWhilePaused,
		},
		"created_at": now,
		"updated_at": now,
	}
	if ps.Lifecycle.Notes != "" {
		doc["lifecycle"].(bson.M)["notes"] = ps.Lifecycle.Notes
	}
	if ps.BillingCycle != "" {
		doc["billing_cycle"] = ps.BillingCycle
	}
	if ps.Credits != nil {
		doc["credits"] = bson.M{
			"amount_display": ps.Credits.AmountDisplay,
			"resets":         ps.Credits.Resets,
			"when_empty":     ps.Credits.WhenEmpty,
		}
	}
	if len(ps.Addons) > 0 {
		addons := make([]bson.M, 0, len(ps.Addons))
		for _, a := range ps.Addons {
			item := bson.M{
				"name":          a.Name,
				"price_display": a.PriceDisplay,
				"period":        a.Period,
			}
			if a.Currency != "" {
				item["currency"] = a.Currency
			}
			if a.Notes != "" {
				item["notes"] = a.Notes
			}
			addons = append(addons, item)
		}
		doc["addons"] = addons
	}
	return doc
}

func tierDoc(
	t TierFixture,
	sheetID, serviceID, tierID primitive.ObjectID,
	meterIDs map[string]primitive.ObjectID,
	now time.Time,
) (bson.M, error) {
	allowances := make([]bson.M, 0, len(t.Allowances))
	for _, a := range t.Allowances {
		item := bson.M{
			"kind":             a.Kind,
			"quantity_display": a.QuantityDisplay,
		}
		if a.BillingMeterSlug != "" {
			mid, ok := meterIDs[a.BillingMeterSlug]
			if !ok {
				return nil, fmt.Errorf("meter %q not in catalog", a.BillingMeterSlug)
			}
			item["billing_meter_id"] = mid
		}
		if a.Resets != "" {
			item["resets"] = a.Resets
		}
		if a.IsHardLimit {
			item["is_hard_limit"] = true
		}
		if a.Notes != "" {
			item["notes"] = a.Notes
		}
		allowances = append(allowances, item)
	}
	doc := bson.M{
		"_id":              tierID,
		"price_sheet_id":   sheetID,
		"service_id":       serviceID,
		"name":             t.Name,
		"sort_order":       t.SortOrder,
		"fee_display":      t.FeeDisplay,
		"fee_period":       t.FeePeriod,
		"is_contact_sales": t.IsContactSales,
		"allowances":       allowances,
		"created_at":       now,
		"updated_at":       now,
	}
	if t.Currency != "" {
		doc["currency"] = t.Currency
	}
	if t.Notes != "" {
		doc["notes"] = t.Notes
	}
	return doc, nil
}

func meterPriceDoc(
	mp MeterPriceFixture,
	sheetID, serviceID, id, meterID primitive.ObjectID,
	tierIDs map[string]primitive.ObjectID,
	now time.Time,
) bson.M {
	doc := bson.M{
		"_id":              id,
		"price_sheet_id":   sheetID,
		"service_id":       serviceID,
		"billing_meter_id": meterID,
		"price_display":    mp.PriceDisplay,
		"unit":             mp.Unit,
		"created_at":       now,
		"updated_at":       now,
	}
	if mp.PriceTierSlug != "" {
		doc["price_tier_id"] = tierIDs[mp.PriceTierSlug]
	}
	if mp.Variant != "" {
		doc["variant"] = mp.Variant
	}
	if mp.Currency != "" {
		doc["currency"] = mp.Currency
	}
	if mp.AmountMinor > 0 {
		doc["amount_minor"] = mp.AmountMinor
	}
	if mp.Notes != "" {
		doc["notes"] = mp.Notes
	}
	return doc
}
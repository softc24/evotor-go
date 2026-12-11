package cloud_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/softc24/evotor-go/cloud"
)

// Official product-type set: developer.evotor.ru/docs/rest_api_get_schemas_products.html.
// Markedness: *_MARKED family plus LOTTERY_TICKET/LOTTERY_PRIZE per the legacy
// marked-type table in the exchange migration behavior-spec; NORMAL, SERVICE and
// ALCOHOL_NOT_MARKED are not marked.
func productTypeWireCases() []struct {
	value  cloud.ProductType
	wire   string
	marked bool
} {
	return []struct {
		value  cloud.ProductType
		wire   string
		marked bool
	}{
		{cloud.ProductTypeNormal, "NORMAL", false},
		{cloud.ProductTypeDairyMarked, "DAIRY_MARKED", true},
		{cloud.ProductTypeWaterMarked, "WATER_MARKED", true},
		{cloud.ProductTypeAlcoholNotMarked, "ALCOHOL_NOT_MARKED", false},
		{cloud.ProductTypeAlcoholMarked, "ALCOHOL_MARKED", true},
		{cloud.ProductTypeNotAlcoholBeerMarked, "NOT_ALCOHOL_BEER_MARKED", true},
		{cloud.ProductTypeBeerMarkedKeg, "BEER_MARKED_KEG", true},
		{cloud.ProductTypeBeerMarked, "BEER_MARKED", true},
		{cloud.ProductTypeShoesMarked, "SHOES_MARKED", true},
		{cloud.ProductTypeService, "SERVICE", false},
		{cloud.ProductTypeMedicineMarked, "MEDICINE_MARKED", true},
		{cloud.ProductTypeTobaccoMarked, "TOBACCO_MARKED", true},
		{cloud.ProductTypePerfumeMarked, "PERFUME_MARKED", true},
		{cloud.ProductTypePhotosMarked, "PHOTOS_MARKED", true},
		{cloud.ProductTypeTyresMarked, "TYRES_MARKED", true},
		{cloud.ProductTypeTobaccoProductsMarked, "TOBACCO_PRODUCTS_MARKED", true},
		{cloud.ProductTypeLightIndustryMarked, "LIGHT_INDUSTRY_MARKED", true},
		{cloud.ProductTypeJewelryMarked, "JEWELRY_MARKED", true},
		{cloud.ProductTypeFurMarked, "FUR_MARKED", true},
		{cloud.ProductTypeBikeMarked, "BIKE_MARKED", true},
		{cloud.ProductTypeLotteryTicket, "LOTTERY_TICKET", true},
		{cloud.ProductTypeLotteryPrize, "LOTTERY_PRIZE", true},
		{cloud.ProductTypeDietarySupplementsMarked, "DIETARY_SUPPLEMENTS_MARKED", true},
		{cloud.ProductTypeAntisepticMarked, "ANTISEPTIC_MARKED", true},
		{cloud.ProductTypeJuiceMarked, "JUICE_MARKED", true},
		{cloud.ProductTypeMedicalDevicesMarked, "MEDICAL_DEVICES_MARKED", true},
		{cloud.ProductTypeWheelchairsMarked, "WHEELCHAIRS_MARKED", true},
		{cloud.ProductTypeVeterinaryMarked, "VETERINARY_MARKED", true},
		{cloud.ProductTypeCaviarMarked, "CAVIAR_MARKED", true},
		{cloud.ProductTypePetFoodMarked, "PET_FOOD_MARKED", true},
		{cloud.ProductTypeVegetableOilMarked, "VEGETABLE_OIL_MARKED", true},
		{cloud.ProductTypeFurslpMarked, "FURSLP_MARKED", true},
		{cloud.ProductTypeAutoFluidsMarked, "AUTO_FLUIDS_MARKED", true},
		{cloud.ProductTypeChemicalsMarked, "CHEMICALS_MARKED", true},
		{cloud.ProductTypeGroceriesMarked, "GROCERIES_MARKED", true},
		{cloud.ProductTypeBuildingMaterialsMarked, "BUILDING_MATERIALS_MARKED", true},
		{cloud.ProductTypeAutopartMarked, "AUTOPART_MARKED", true},
		{cloud.ProductTypeToysMarked, "TOYS_MARKED", true},
		{cloud.ProductTypePreservesMarked, "PRESERVES_MARKED", true},
		{cloud.ProductTypeOpticfiberMarked, "OPTICFIBER_MARKED", true},
		{cloud.ProductTypeHeaterMarked, "HEATER_MARKED", true},
		{cloud.ProductTypeBooksMarked, "BOOKS_MARKED", true},
		{cloud.ProductTypeCableProductsMarked, "CABLE_PRODUCTS_MARKED", true},
		{cloud.ProductTypeRadioMarked, "RADIO_MARKED", true},
		{cloud.ProductTypePyrotechnicsMarked, "PYROTECHNICS_MARKED", true},
	}
}

func TestProductTypeWireValuesAndMarkedness(t *testing.T) {
	t.Parallel()

	cases := productTypeWireCases()
	if len(cases) != 45 {
		t.Fatalf("product type table must cover all 45 official types, got %d", len(cases))
	}

	seen := make(map[string]bool, len(cases))
	for _, tc := range cases {
		if seen[tc.wire] {
			t.Fatalf("duplicate wire value in table: %s", tc.wire)
		}
		seen[tc.wire] = true
	}

	for _, tc := range cases {
		t.Run(tc.wire, func(t *testing.T) {
			t.Parallel()

			if string(tc.value) != tc.wire {
				t.Error("enum constant must match the official wire value")
			}
			if tc.value.IsMarked() != tc.marked {
				t.Error("IsMarked mismatch")
			}
		})
	}
}

func TestMarkedTypesListing(t *testing.T) {
	t.Parallel()

	marked := cloud.MarkedTypes()
	if len(marked) != 42 {
		t.Fatalf("MarkedTypes must list 42 marked types, got %d", len(marked))
	}

	for _, productType := range marked {
		if !productType.IsMarked() {
			t.Error("every listed type must satisfy IsMarked")
		}
	}

	unmarked := []cloud.ProductType{
		cloud.ProductTypeNormal,
		cloud.ProductTypeService,
		cloud.ProductTypeAlcoholNotMarked,
	}
	for _, productType := range unmarked {
		if productType.IsMarked() {
			t.Error("unmarked type must not satisfy IsMarked")
		}
		for _, listed := range marked {
			if listed == productType {
				t.Error("unmarked type must not appear in MarkedTypes")
			}
		}
	}
}

func TestProductTypeJSONRoundTrip(t *testing.T) {
	t.Parallel()

	product := goldenProduct()
	product.Type = cloud.ProductTypeFurMarked

	body, err := json.Marshal(product)
	if err != nil {
		t.Fatal("marshal failed")
	}
	if !strings.Contains(string(body), `"type":"FUR_MARKED"`) {
		t.Error("DTO must emit the enum wire value unchanged")
	}

	var decoded cloud.Product
	err = json.Unmarshal(body, &decoded)
	if err != nil {
		t.Fatal("unmarshal failed")
	}
	if decoded.Type != cloud.ProductTypeFurMarked {
		t.Error("DTO must decode the enum wire value")
	}
}

func TestPositionProductTypeJSON(t *testing.T) {
	t.Parallel()

	var position cloud.PositionProductDetails
	if err := json.Unmarshal([]byte(`{"product_type":"ALCOHOL_MARKED"}`), &position); err != nil {
		t.Fatal("unmarshal failed")
	}
	if position.ProductType != cloud.ProductTypeAlcoholMarked {
		t.Error("position product_type must decode to the enum")
	}
}

func TestProductTypeUnknownValueNotMarked(t *testing.T) {
	t.Parallel()

	var product cloud.Product
	if err := json.Unmarshal([]byte(`{"type":"FUTURE_TYPE"}`), &product); err != nil {
		t.Fatal("unknown type must still decode")
	}
	if product.Type.IsMarked() {
		t.Error("unknown type must not be treated as marked")
	}
}

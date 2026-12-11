package cloud

import "slices"

const (
	ProductTypeNormal                   ProductType = "NORMAL"
	ProductTypeDairyMarked              ProductType = "DAIRY_MARKED"
	ProductTypeWaterMarked              ProductType = "WATER_MARKED"
	ProductTypeAlcoholNotMarked         ProductType = "ALCOHOL_NOT_MARKED"
	ProductTypeAlcoholMarked            ProductType = "ALCOHOL_MARKED"
	ProductTypeNotAlcoholBeerMarked     ProductType = "NOT_ALCOHOL_BEER_MARKED"
	ProductTypeBeerMarkedKeg            ProductType = "BEER_MARKED_KEG"
	ProductTypeBeerMarked               ProductType = "BEER_MARKED"
	ProductTypeShoesMarked              ProductType = "SHOES_MARKED"
	ProductTypeService                  ProductType = "SERVICE"
	ProductTypeMedicineMarked           ProductType = "MEDICINE_MARKED"
	ProductTypeTobaccoMarked            ProductType = "TOBACCO_MARKED"
	ProductTypePerfumeMarked            ProductType = "PERFUME_MARKED"
	ProductTypePhotosMarked             ProductType = "PHOTOS_MARKED"
	ProductTypeTyresMarked              ProductType = "TYRES_MARKED"
	ProductTypeTobaccoProductsMarked    ProductType = "TOBACCO_PRODUCTS_MARKED"
	ProductTypeLightIndustryMarked      ProductType = "LIGHT_INDUSTRY_MARKED"
	ProductTypeJewelryMarked            ProductType = "JEWELRY_MARKED"
	ProductTypeFurMarked                ProductType = "FUR_MARKED"
	ProductTypeBikeMarked               ProductType = "BIKE_MARKED"
	ProductTypeLotteryTicket            ProductType = "LOTTERY_TICKET"
	ProductTypeLotteryPrize             ProductType = "LOTTERY_PRIZE"
	ProductTypeDietarySupplementsMarked ProductType = "DIETARY_SUPPLEMENTS_MARKED"
	ProductTypeAntisepticMarked         ProductType = "ANTISEPTIC_MARKED"
	ProductTypeJuiceMarked              ProductType = "JUICE_MARKED"
	ProductTypeMedicalDevicesMarked     ProductType = "MEDICAL_DEVICES_MARKED"
	ProductTypeWheelchairsMarked        ProductType = "WHEELCHAIRS_MARKED"
	ProductTypeVeterinaryMarked         ProductType = "VETERINARY_MARKED"
	ProductTypeCaviarMarked             ProductType = "CAVIAR_MARKED"
	ProductTypePetFoodMarked            ProductType = "PET_FOOD_MARKED"
	ProductTypeVegetableOilMarked       ProductType = "VEGETABLE_OIL_MARKED"
	ProductTypeFurslpMarked             ProductType = "FURSLP_MARKED"
	ProductTypeAutoFluidsMarked         ProductType = "AUTO_FLUIDS_MARKED"
	ProductTypeChemicalsMarked          ProductType = "CHEMICALS_MARKED"
	ProductTypeGroceriesMarked          ProductType = "GROCERIES_MARKED"
	ProductTypeBuildingMaterialsMarked  ProductType = "BUILDING_MATERIALS_MARKED"
	ProductTypeAutopartMarked           ProductType = "AUTOPART_MARKED"
	ProductTypeToysMarked               ProductType = "TOYS_MARKED"
	ProductTypePreservesMarked          ProductType = "PRESERVES_MARKED"
	ProductTypeOpticfiberMarked         ProductType = "OPTICFIBER_MARKED"
	ProductTypeHeaterMarked             ProductType = "HEATER_MARKED"
	ProductTypeBooksMarked              ProductType = "BOOKS_MARKED"
	ProductTypeCableProductsMarked      ProductType = "CABLE_PRODUCTS_MARKED"
	ProductTypeRadioMarked              ProductType = "RADIO_MARKED"
	ProductTypePyrotechnicsMarked       ProductType = "PYROTECHNICS_MARKED"
)

// ProductType is the fixed set of Evotor Cloud product types.
// Source: developer.evotor.ru/docs/rest_api_get_schemas_products.html.
type ProductType string

// MarkedTypes returns the product types that require per-item marking.
// The returned slice is freshly allocated on every call.
//
// Markedness follows the official *_MARKED schema family; LOTTERY_TICKET and
// LOTTERY_PRIZE are marked per the legacy marked-type table in the exchange
// migration behavior-spec. NORMAL, SERVICE and ALCOHOL_NOT_MARKED are not marked.
func MarkedTypes() []ProductType {
	return []ProductType{
		ProductTypeDairyMarked,
		ProductTypeWaterMarked,
		ProductTypeAlcoholMarked,
		ProductTypeNotAlcoholBeerMarked,
		ProductTypeBeerMarkedKeg,
		ProductTypeBeerMarked,
		ProductTypeShoesMarked,
		ProductTypeMedicineMarked,
		ProductTypeTobaccoMarked,
		ProductTypePerfumeMarked,
		ProductTypePhotosMarked,
		ProductTypeTyresMarked,
		ProductTypeTobaccoProductsMarked,
		ProductTypeLightIndustryMarked,
		ProductTypeJewelryMarked,
		ProductTypeFurMarked,
		ProductTypeBikeMarked,
		ProductTypeLotteryTicket,
		ProductTypeLotteryPrize,
		ProductTypeDietarySupplementsMarked,
		ProductTypeAntisepticMarked,
		ProductTypeJuiceMarked,
		ProductTypeMedicalDevicesMarked,
		ProductTypeWheelchairsMarked,
		ProductTypeVeterinaryMarked,
		ProductTypeCaviarMarked,
		ProductTypePetFoodMarked,
		ProductTypeVegetableOilMarked,
		ProductTypeFurslpMarked,
		ProductTypeAutoFluidsMarked,
		ProductTypeChemicalsMarked,
		ProductTypeGroceriesMarked,
		ProductTypeBuildingMaterialsMarked,
		ProductTypeAutopartMarked,
		ProductTypeToysMarked,
		ProductTypePreservesMarked,
		ProductTypeOpticfiberMarked,
		ProductTypeHeaterMarked,
		ProductTypeBooksMarked,
		ProductTypeCableProductsMarked,
		ProductTypeRadioMarked,
		ProductTypePyrotechnicsMarked,
	}
}

// IsMarked is true when the product type requires per-item marking.
// Unknown or future wire values are not marked.
func (t ProductType) IsMarked() bool {
	return slices.Contains(MarkedTypes(), t)
}

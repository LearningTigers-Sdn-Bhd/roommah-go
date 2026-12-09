package booking

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/db"

	"app/actions/core"
	"app/actions/ledger"
	"app/models"
)

const maxBookingUnitPhotos = 12

const BookingUnitPhotoBytes = 2 << 20

var (
	ErrBookingPhotoInvalid = errors.New("Upload a JPEG, PNG or WebP image up to 2 MB.")
	ErrBookingPhotoLimit   = errors.New("This gallery already has 12 visible photos. Hide a photo before adding another.")
)

type BookingUnitGallery struct {
	UnitTypeID int64                     `json:"unit_type_id"`
	Photos     []models.BookingUnitPhoto `json:"photos"`
	Amenities  []string                  `json:"amenities"`
}

func StaffBookingUnitPhotos(ctx context.Context, prop *models.Property, unitTypeID int64) ([]models.BookingUnitPhoto, error) {
	photos, err := db.Select[models.BookingUnitPhoto](ctx, `
		select id, unit_type_id, alt_text, position, active
		from booking_unit_photos where property_id = ? and unit_type_id = ?
		order by position, id
	`, prop.ID, unitTypeID)
	for i := range photos {
		photos[i].URL = fmt.Sprintf("/p/%s/settings/booking-website/units/%d/photos/%d/image", prop.Code, unitTypeID, photos[i].ID)
	}
	return photos, err
}

func PublicBookingGalleries(ctx context.Context, prop *models.Property) ([]BookingUnitGallery, error) {
	unitTypes, err := db.Select[int64](ctx, "select ut.id from unit_types ut where ut.property_id = ? and "+publicGalleryTypeSQL+" order by ut.position, ut.id", prop.ID)
	if err != nil {
		return nil, err
	}
	rows, err := loadPublicGalleryPhotos(ctx, prop.ID)
	if err != nil {
		return nil, err
	}
	amenities, err := publicUnitAmenities(ctx, prop.ID)
	if err != nil {
		return nil, err
	}
	out := make([]BookingUnitGallery, 0, len(unitTypes))
	for _, id := range unitTypes {
		gallery := BookingUnitGallery{UnitTypeID: id, Photos: []models.BookingUnitPhoto{}, Amenities: []string{}}
		for _, photo := range rows {
			if photo.UnitTypeID == id {
				photo.URL = fmt.Sprintf("/book/%s/units/%d/photos/%d", prop.Code, id, photo.ID)
				gallery.Photos = append(gallery.Photos, photo)
			}
		}
		for _, amenity := range amenities {
			if amenity.UnitTypeID == id {
				gallery.Amenities = append(gallery.Amenities, amenity.Name)
			}
		}
		out = append(out, gallery)
	}
	return out, nil
}

type PublicUnitType struct {
	Name           string   `json:"name"`
	Description    *string  `json:"description,omitempty"`
	MaxAdults      int      `json:"max_adults"`
	MaxChildren    int      `json:"max_children"`
	SmokingAllowed bool     `json:"smoking_allowed"`
	PetsAllowed    bool     `json:"pets_allowed"`
	Amenities      []string `json:"amenities,omitempty"`
	ID             int64    `json:"-"`
}

func PublicBookingUnitTypes(ctx context.Context, prop *models.Property) ([]PublicUnitType, error) {
	rows, err := db.Select[PublicUnitType](ctx, `
		select ut.id, ut.name, ut.description, ut.max_adults, ut.max_children, ut.smoking_allowed, ut.pets_allowed
		from unit_types ut where ut.property_id = ? and `+publicGalleryTypeSQL+` order by ut.position, ut.id
	`, prop.ID)
	if err != nil {
		return nil, err
	}
	amenities, err := publicUnitAmenities(ctx, prop.ID)
	if err != nil {
		return nil, err
	}
	byType := make(map[int64][]string)
	for _, amenity := range amenities {
		byType[amenity.UnitTypeID] = append(byType[amenity.UnitTypeID], amenity.Name)
	}
	for i := range rows {
		rows[i].Amenities = byType[rows[i].ID]
	}
	return rows, nil
}

const publicGalleryTypeSQL = `
	ut.archived_at is null and exists (
		select 1 from rate_plan_unit_types link join rate_plans rp on rp.id = link.rate_plan_id and rp.property_id = ut.property_id
		where link.unit_type_id = ut.id and rp.active and rp.bookable_online and rp.archived_at is null
			and rp.company_access = 'everyone'
	)
`

func loadPublicGalleryPhotos(ctx context.Context, propertyID int64) ([]models.BookingUnitPhoto, error) {
	return db.Select[models.BookingUnitPhoto](ctx, `
		select p.id, p.unit_type_id, p.alt_text, p.position, p.active from booking_unit_photos p
		join unit_types ut on ut.id = p.unit_type_id and ut.property_id = p.property_id
		where p.property_id = ? and p.active and `+publicGalleryTypeSQL+`
		order by p.position, p.id
	`, propertyID)
}

type galleryAmenity struct {
	UnitTypeID int64
	Name       string
}

func publicUnitAmenities(ctx context.Context, propertyID int64) ([]galleryAmenity, error) {
	return db.Select[galleryAmenity](ctx, `
		select l.unit_type_id, e.name from booking_registry_links l join booking_registry_entries e on e.id = l.entry_id
		join booking_amenity_categories c on c.id = e.category_id
		where l.property_id = ? and l.unit_type_id is not null and l.active and e.kind = 'unit_amenity'
			and e.status in ('approved', 'retired')
		order by c.position, l.position, e.position, e.name
	`, propertyID)
}

type BookingPhotoImage struct {
	Image []byte
	MIME  string
}

func LoadBookingUnitImage(ctx context.Context, propertyID, unitTypeID, photoID int64, public bool) (BookingPhotoImage, error) {
	visible := ""
	if public {
		visible = " and p.active and " + publicGalleryTypeSQL
	}
	return db.SelectOne[BookingPhotoImage](ctx, `
		select p.image, p.mime from booking_unit_photos p
		join unit_types ut on ut.id = p.unit_type_id and ut.property_id = p.property_id
		where p.property_id = ? and p.unit_type_id = ? and p.id = ? and ut.archived_at is null`+visible,
		propertyID, unitTypeID, photoID)
}

func StoreBookingUnitPhoto(ctx context.Context, prop *models.Property, actor *models.User, photo models.BookingUnitPhoto, image []byte) error {
	mime := http.DetectContentType(image)
	if len(image) == 0 || len(image) > BookingUnitPhotoBytes || (mime != "image/jpeg" && mime != "image/png" && mime != "image/webp") {
		return ErrBookingPhotoInvalid
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := ledger.LockUnitType(ctx, prop.ID, photo.UnitTypeID); err != nil {
			return err
		}
		if err := bookingPhotoLimit(ctx, prop.ID, photo.UnitTypeID, 0); err != nil {
			return err
		}
		id, err := db.SelectOne[int64](ctx, `
			insert into booking_unit_photos (property_id, unit_type_id, alt_text, position, active, mime, image)
			values (?, ?, ?, ?, true, ?, ?) returning id
		`, prop.ID, photo.UnitTypeID, strings.TrimSpace(photo.AltText), photo.Position, mime, image)
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "booking.unit_photo_uploaded", "booking_unit_photo", id, map[string]any{"unit_type_id": photo.UnitTypeID})
	})
}

func UpdateBookingUnitPhoto(ctx context.Context, prop *models.Property, actor *models.User, photo models.BookingUnitPhoto) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := ledger.LockUnitType(ctx, prop.ID, photo.UnitTypeID); err != nil {
			return err
		}
		if photo.Active {
			if err := bookingPhotoLimit(ctx, prop.ID, photo.UnitTypeID, photo.ID); err != nil {
				return err
			}
		}
		id, err := db.SelectOne[int64](ctx, `
			update booking_unit_photos set active = ?, alt_text = ?, position = ?, updated_at = now()
			where property_id = ? and unit_type_id = ? and id = ? returning id
		`, photo.Active, strings.TrimSpace(photo.AltText), photo.Position, prop.ID, photo.UnitTypeID, photo.ID)
		if err != nil {
			return err
		}
		return core.LogActivity(ctx, &prop.ID, actor, "booking.unit_photo_updated", "booking_unit_photo", id,
			map[string]any{"unit_type_id": photo.UnitTypeID, "active": photo.Active, "position": photo.Position, "alt_text": photo.AltText})
	})
}

func bookingPhotoLimit(ctx context.Context, propertyID, unitTypeID, exclude int64) error {
	count, err := db.SelectOne[int](ctx, "select count(*) from booking_unit_photos where property_id = ? and unit_type_id = ? and id <> ? and active", propertyID, unitTypeID, exclude)
	if err == nil && count >= maxBookingUnitPhotos {
		return ErrBookingPhotoLimit
	}
	return err
}

package aiassistant_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/actions/aiassistant"
	"app/actions/ledger"
	"app/database/factories"
	"app/models"
)

func TestChatContactsLinkUnlinkAndFollowGuestMerge(t *testing.T) {
	f, connection, _ := apiChatFixture(t)
	ctx := f.client.Context()
	thread, err := aiassistant.FindOrStartAPIThread(ctx, &f.prop, connection, aiassistant.APIMessage{
		Channel: models.AIChannelWhatsApp, Reference: "60123456789", GuestName: "Aisha",
	})
	if err != nil || thread.AIContactID == nil {
		t.Fatalf("create contact: %+v, %v", thread, err)
	}
	contactID := *thread.AIContactID
	duplicate := f.client.Create(factories.Guest.For("property", f.prop), func(g *models.Guest) {
		g.Name, g.Phone = "Aisha", new("012-3456789")
	})
	keep := f.client.Create(factories.Guest.For("property", f.prop))
	otherProperty := f.client.Create(factories.Property)
	other := f.client.Create(factories.Guest.For("property", otherProperty))
	base := "/p/" + f.prop.Code + "/ai-chats/contacts"
	path := fmt.Sprintf("%s/%d", base, contactID)
	staff := f.client.ActingAs(&f.owner)
	staff.Get(base+"?q=012345").AssertOK().AssertInertia("Operations/AiContacts").AssertProp("rows.0.name", "Aisha")
	staff.Get(path+"?thread="+thread.ID).AssertOK().AssertInertia("Operations/AiContact").
		AssertProp("contact.phone", "+60123456789").AssertProp("choices.0.exactMatch", true)
	staff.WithHeader("Referer", path).PostJSON(path+"/link", map[string]int64{"guest_id": other.ID}).AssertNotFound()
	staff.WithHeader("Referer", path).PostJSON(path+"/link", map[string]int64{"guest_id": duplicate.ID}).AssertRedirect(path)
	f.client.AssertDatabaseHas("ai_contacts", db.Values{"id": contactID, "guest_id": duplicate.ID})
	if err := ledger.MergeGuests(ctx, &f.prop, &f.owner, keep.ID, duplicate.ID); err != nil {
		t.Fatal(err)
	}
	f.client.AssertDatabaseHas("ai_contacts", db.Values{"id": contactID, "guest_id": keep.ID})
	staff.WithHeader("Referer", path).Delete(path + "/link").AssertRedirect(path)
	f.client.AssertDatabaseHas("ai_contacts", db.Values{"id": contactID, "guest_id": nil})
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": thread.ID, "ai_contact_id": contactID})
}

func TestQuietContactPurgeKeepsGuestLinkAndThread(t *testing.T) {
	f, connection, _ := apiChatFixture(t)
	ctx := f.client.Context()
	thread, err := aiassistant.FindOrStartAPIThread(ctx, &f.prop, connection, aiassistant.APIMessage{
		Channel: models.AIChannelWhatsApp, Reference: "60123456789", GuestName: "Aisha",
	})
	if err != nil || thread.AIContactID == nil {
		t.Fatalf("create contact: %+v, %v", thread, err)
	}
	guest := f.client.Create(factories.Guest.For("property", f.prop))
	if err := aiassistant.LinkAIContactToGuest(ctx, &f.prop, &f.owner, *thread.AIContactID, guest.ID); err != nil {
		t.Fatal(err)
	}
	f.client.Travel(91 * 24 * time.Hour)
	if err := aiassistant.PurgeMessageText(f.client.Context()); err != nil {
		t.Fatal(err)
	}
	f.client.AssertDatabaseHas("ai_contacts", db.Values{
		"id": *thread.AIContactID, "guest_id": guest.ID, "name": nil, "phone_encrypted": nil,
	})
	f.client.AssertDatabaseHas("ai_threads", db.Values{"id": thread.ID, "ai_contact_id": *thread.AIContactID})
}

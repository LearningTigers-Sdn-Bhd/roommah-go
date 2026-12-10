package mails

// DeliveryTag is the provider tag that links a delivery webhook to its mail log row.
const DeliveryTag = "mail_log"

func deliveryTags(ref string) map[string]string {
	if ref == "" {
		return nil
	}
	return map[string]string{DeliveryTag: ref}
}

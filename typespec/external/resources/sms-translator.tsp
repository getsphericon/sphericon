import "../../common/scalars.tsp";
import "../../common/integrations.tsp";

namespace Sphericon;

/**
 * One JSON POST to the configured SMS over HTTP translator, authenticated with the configured account id and secret via HTTP Basic authentication. The request's `Sphericon-Version` header identifies the external API version defining this body and the answer. Reply with JSON as defined by `SmsTranslatorAnswer`. This operation is served by the translator.
 */
model SmsTranslatorRequest {
  /** Stable opaque Outbound message id, the same on a retry. Null for a Test send, which records no Outbound message. */
  outboundMessageId: EntityId | null;

  /** Configured sender */
  sender: SmsHttpSender;

  /** Destination phone number in E.164 */
  destination: string;

  /** Rendered text to forward */
  text: string;

  /** The Integration's current generic Ingest URL. Use it to post an SmsTranslatorDeliveryNotice or an array of notices signed using Standard Webhooks. Null for a Test send, which requests no report.
   *
   * An Integration that declares `receivesReplies` also accepts signed SmsTranslatorInboundMessage items on this URL, alone or in an array with Delivery notices.
   */
  reportUrl: url | null;

  /** Latest permissible delivery time (RFC 3339). Null for an unrestricted Sending window and for a Test send. Pass the deadline to the provider when present. */
  latestDeliveryAt: Timestamp | null;
}

/** The provider accepted the message. Reply with a 2xx status to confirm hand-over. */
model SmsTranslatorAccepted {
  status: "accepted";

  /** Non-empty provider message id. Use it in later delivery reports. */
  providerMessageId: SmsTranslatorProviderId;
}

/** Normalized SMS refusal reason. Only rate and transient permit retries of a send. */
enum SmsTranslatorRefusalReason {
  account,
  rate,
  transient,
  destination,
  opted_out,
  dead_number,
  ambiguous,

  /** The provider refused the message for its content. This counts toward a sending SMS Broadcast's content Hold without changing consent, reachability or Integration standing. */
  content,
}

/** Definitive refusal. Reply with a 2xx, 4xx or 5xx status and this body only when the provider definitively refused the message. */
model SmsTranslatorRefused {
  status: "refused";

  /** An unknown refusal reason is treated as ambiguous. A content refusal fails the send. */
  reason: SmsTranslatorRefusalReason;

  /** Original provider code as a string. Use an empty string when the provider gave no code. */
  code: string;

  /** Provider explanation suitable for the Workspace to read */
  explanation: string;
}

/** A definite answer. An absent or unusable answer after hand-over leaves a production message Unconfirmed. */
@discriminated(#{ envelope: "none", discriminatorPropertyName: "status" })
union SmsTranslatorAnswer {
  accepted: SmsTranslatorAccepted,
  refused: SmsTranslatorRefused,
}

/** Final report for a previously accepted SMS. Sign the JSON using Standard Webhooks. */
model SmsTranslatorDeliveryNotice {
  channel: "sms";
  kind: "delivery" | "undelivered";

  /** Unique provider event id. */
  id: SmsTranslatorProviderId;

  /** The previously returned providerMessageId. The recipient number is read from the matched message. */
  message_id: SmsTranslatorProviderId;

  /** Original provider code when reporting an undelivered SMS. */
  error_code?: string;

  /** Provider explanation when reporting an undelivered SMS. */
  reason?: string;

  /** Normalized refusal reason for an undelivered SMS. An unknown value is treated as ambiguous. Content counts toward the Broadcast Hold while the original send remains Sent. */
  sms_refusal?: SmsTranslatorRefusalReason;
}

/** A non-empty provider identifier of at most 255 UTF-8 bytes. */
@minLength(1)
@maxLength(255)
scalar SmsTranslatorProviderId extends string;

/** An SMS reply for an Integration that declares receivesReplies. Sign the JSON using Standard Webhooks. */
model SmsTranslatorInboundMessage {
  channel: "sms";
  kind: "inbound_message";

  /** Unique provider event id, kept the same on retries. */
  id: SmsTranslatorProviderId;

  /** The sender's phone number in E.164. */
  destination: string;

  /** The received text. */
  text: string;

  /** The provider id of the inbound SMS. */
  message_id: SmsTranslatorProviderId;

  /** When the reply occurred. */
  occurred_at?: Timestamp;
}

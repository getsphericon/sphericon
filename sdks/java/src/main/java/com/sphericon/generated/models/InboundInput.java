package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * The Inbound adapter an Integration reads its provider&apos;s callbacks with, and its settings, as an update writes it, discriminated by `adapter`. Changing the adapter requires its settings in full: no secret carries over. An Amazon SES integration may take `ses`; an SMTP integration may also take `postmark`, `mailgun` or `generic`; an SMS over HTTP integration may take `generic`; a Telegram integration always reads with `telegram`, and a Twilio integration with `twilio`, which no other integration takes
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class InboundInput implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link InboundInput} and sets the default values.
     */
    public InboundInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link InboundInput}
     */
    @jakarta.annotation.Nonnull
    public static InboundInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new InboundInput();
    }
    /**
     * Gets the adapter property value. The adapter property
     * @return a {@link InboundInputAdapter}
     */
    @jakarta.annotation.Nullable
    public InboundInputAdapter getAdapter() {
        return this.backingStore.get("adapter");
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
    }
    /**
     * Gets the authToken property value. The Auth Token of the Twilio account, which signs every callback even when messages are sent with an API key. Rotates as `secret` of SES&apos;s event-publishing form does. A Twilio account that sends with its Auth Token has its callbacks signed with that token when a create leaves the adapter out
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAuthToken() {
        return this.backingStore.get("authToken");
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("adapter", (n) -> { this.setAdapter(n.getEnumValue(InboundInputAdapter::forValue)); });
        deserializerMap.put("authToken", (n) -> { this.setAuthToken(n.getStringValue()); });
        deserializerMap.put("form", (n) -> { this.setForm(n.getObjectValue(SesFormInput::createFromDiscriminatorValue)); });
        deserializerMap.put("receivesReplies", (n) -> { this.setReceivesReplies(n.getBooleanValue()); });
        deserializerMap.put("reports", (n) -> { this.setReports(n.getCollectionOfEnumValues(GenericReport::forValue)); });
        deserializerMap.put("secret", (n) -> { this.setSecret(n.getStringValue()); });
        deserializerMap.put("signingKey", (n) -> { this.setSigningKey(n.getStringValue()); });
        deserializerMap.put("user", (n) -> { this.setUser(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the form property value. The form SES&apos;s callbacks are read in, with its settings, as an update writes it. Changing the form requires the new form&apos;s settings in full: no secret carries over
     * @return a {@link SesFormInput}
     */
    @jakarta.annotation.Nullable
    public SesFormInput getForm() {
        return this.backingStore.get("form");
    }
    /**
     * Gets the receivesReplies property value. Whether the SMS over HTTP translator forwards Inbound messages, independently of its Delivery notices. Defaults to false when omitted.
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getReceivesReplies() {
        return this.backingStore.get("receivesReplies");
    }
    /**
     * Gets the reports property value. The kinds of notice, besides bounces, delays and drops, that this sender reports: a kind left out is stored but counts in no rate and no run of soft bounces. May be empty
     * @return a {@link java.util.List<GenericReport>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<GenericReport> getReports() {
        return this.backingStore.get("reports");
    }
    /**
     * Gets the secret property value. The basic auth password set in the webhook URL. Rotates as `secret` of SES&apos;s event-publishing form does
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSecret() {
        return this.backingStore.get("secret");
    }
    /**
     * Gets the signingKey property value. The account-wide HTTP webhook signing key (Mailgun&apos;s Settings, API Security; not an API key). Rotates as `secret` of SES&apos;s event-publishing form does
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSigningKey() {
        return this.backingStore.get("signingKey");
    }
    /**
     * Gets the user property value. The basic auth user name set in the webhook URL
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getUser() {
        return this.backingStore.get("user");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("adapter", this.getAdapter());
        writer.writeStringValue("authToken", this.getAuthToken());
        writer.writeObjectValue("form", this.getForm());
        writer.writeBooleanValue("receivesReplies", this.getReceivesReplies());
        writer.writeCollectionOfEnumValues("reports", this.getReports());
        writer.writeStringValue("secret", this.getSecret());
        writer.writeStringValue("signingKey", this.getSigningKey());
        writer.writeStringValue("user", this.getUser());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the adapter property value. The adapter property
     * @param value Value to set for the adapter property.
     */
    public void setAdapter(@jakarta.annotation.Nullable final InboundInputAdapter value) {
        this.backingStore.set("adapter", value);
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the authToken property value. The Auth Token of the Twilio account, which signs every callback even when messages are sent with an API key. Rotates as `secret` of SES&apos;s event-publishing form does. A Twilio account that sends with its Auth Token has its callbacks signed with that token when a create leaves the adapter out
     * @param value Value to set for the authToken property.
     */
    public void setAuthToken(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("authToken", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the form property value. The form SES&apos;s callbacks are read in, with its settings, as an update writes it. Changing the form requires the new form&apos;s settings in full: no secret carries over
     * @param value Value to set for the form property.
     */
    public void setForm(@jakarta.annotation.Nullable final SesFormInput value) {
        this.backingStore.set("form", value);
    }
    /**
     * Sets the receivesReplies property value. Whether the SMS over HTTP translator forwards Inbound messages, independently of its Delivery notices. Defaults to false when omitted.
     * @param value Value to set for the receivesReplies property.
     */
    public void setReceivesReplies(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("receivesReplies", value);
    }
    /**
     * Sets the reports property value. The kinds of notice, besides bounces, delays and drops, that this sender reports: a kind left out is stored but counts in no rate and no run of soft bounces. May be empty
     * @param value Value to set for the reports property.
     */
    public void setReports(@jakarta.annotation.Nullable final java.util.List<GenericReport> value) {
        this.backingStore.set("reports", value);
    }
    /**
     * Sets the secret property value. The basic auth password set in the webhook URL. Rotates as `secret` of SES&apos;s event-publishing form does
     * @param value Value to set for the secret property.
     */
    public void setSecret(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("secret", value);
    }
    /**
     * Sets the signingKey property value. The account-wide HTTP webhook signing key (Mailgun&apos;s Settings, API Security; not an API key). Rotates as `secret` of SES&apos;s event-publishing form does
     * @param value Value to set for the signingKey property.
     */
    public void setSigningKey(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("signingKey", value);
    }
    /**
     * Sets the user property value. The basic auth user name set in the webhook URL
     * @param value Value to set for the user property.
     */
    public void setUser(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("user", value);
    }
}

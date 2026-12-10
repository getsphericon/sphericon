package com.sphericon.generated.models;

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
 * Request body for recording consent collected outside sphericon
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateConfirmationInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateConfirmationInput} and sets the default values.
     */
    public CreateConfirmationInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateConfirmationInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateConfirmationInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateConfirmationInput();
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
     * Gets the brand property value. The brand the person agreed to hear from
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBrand() {
        return this.backingStore.get("brand");
    }
    /**
     * Gets the channel property value. The Channel the consent is for: `email` or `sms`. A Telegram chat is its own opt-in and takes none
     * @return a {@link ConsentChannel}
     */
    @jakarta.annotation.Nullable
    public ConsentChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the destination property value. What consented: an email address on `email`, a phone number with its country code on `sms` (stored in E.164)
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("brand", (n) -> { this.setBrand(n.getStringValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(ConsentChannel::forValue)); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getStringValue()); });
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("source", (n) -> { this.setSource(n.getStringValue()); });
        deserializerMap.put("wording", (n) -> { this.setWording(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the occurredAt property value. When the person gave the consent; now when omitted. A time in the future is taken as now. Consent given before the destination last withdrew it changes nothing
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getOccurredAt() {
        return this.backingStore.get("occurredAt");
    }
    /**
     * Gets the source property value. Where the consent was collected: a form, a page, a checkout, a verification service
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSource() {
        return this.backingStore.get("source");
    }
    /**
     * Gets the wording property value. The consent wording the person was shown and agreed to
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getWording() {
        return this.backingStore.get("wording");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("brand", this.getBrand());
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeStringValue("destination", this.getDestination());
        writer.writeObjectValue("occurredAt", this.getOccurredAt());
        writer.writeStringValue("source", this.getSource());
        writer.writeStringValue("wording", this.getWording());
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
     * Sets the brand property value. The brand the person agreed to hear from
     * @param value Value to set for the brand property.
     */
    public void setBrand(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("brand", value);
    }
    /**
     * Sets the channel property value. The Channel the consent is for: `email` or `sms`. A Telegram chat is its own opt-in and takes none
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final ConsentChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the destination property value. What consented: an email address on `email`, a phone number with its country code on `sms` (stored in E.164)
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the occurredAt property value. When the person gave the consent; now when omitted. A time in the future is taken as now. Consent given before the destination last withdrew it changes nothing
     * @param value Value to set for the occurredAt property.
     */
    public void setOccurredAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("occurredAt", value);
    }
    /**
     * Sets the source property value. Where the consent was collected: a form, a page, a checkout, a verification service
     * @param value Value to set for the source property.
     */
    public void setSource(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("source", value);
    }
    /**
     * Sets the wording property value. The consent wording the person was shown and agreed to
     * @param value Value to set for the wording property.
     */
    public void setWording(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("wording", value);
    }
}

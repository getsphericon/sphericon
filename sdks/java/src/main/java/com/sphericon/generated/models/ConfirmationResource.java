package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * A recorded consent of a destination on a Channel (ADR 0077): on `sms` a text goes only to a number that has one
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConfirmationResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConfirmationResource} and sets the default values.
     */
    public ConfirmationResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConfirmationResource}
     */
    @jakarta.annotation.Nonnull
    public static ConfirmationResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConfirmationResource();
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
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the brand property value. The brand the person agreed to hear from; null when the confirmation carries no evidence
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBrand() {
        return this.backingStore.get("brand");
    }
    /**
     * Gets the channel property value. The Channel the confirmation is on
     * @return a {@link ConsentChannel}
     */
    @jakarta.annotation.Nullable
    public ConsentChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the createdAt property value. When the consent was recorded
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the destination property value. Normalized destination: the phone number in E.164 on `sms`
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("brand", (n) -> { this.setBrand(n.getStringValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(ConsentChannel::forValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getStringValue()); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("provenance", (n) -> { this.setProvenance(n.getEnumValue(ConfirmationProvenance::forValue)); });
        deserializerMap.put("source", (n) -> { this.setSource(n.getStringValue()); });
        deserializerMap.put("wording", (n) -> { this.setWording(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the provenance property value. How the consent was obtained
     * @return a {@link ConfirmationProvenance}
     */
    @jakarta.annotation.Nullable
    public ConfirmationProvenance getProvenance() {
        return this.backingStore.get("provenance");
    }
    /**
     * Gets the source property value. Where the consent was collected; null when the confirmation carries no evidence
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSource() {
        return this.backingStore.get("source");
    }
    /**
     * Gets the wording property value. The consent wording the person was shown; null when the confirmation carries no evidence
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
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeStringValue("destination", this.getDestination());
        writer.writeStringValue("id", this.getId());
        writer.writeEnumValue("provenance", this.getProvenance());
        writer.writeStringValue("source", this.getSource());
        writer.writeStringValue("wording", this.getWording());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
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
     * Sets the brand property value. The brand the person agreed to hear from; null when the confirmation carries no evidence
     * @param value Value to set for the brand property.
     */
    public void setBrand(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("brand", value);
    }
    /**
     * Sets the channel property value. The Channel the confirmation is on
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final ConsentChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the createdAt property value. When the consent was recorded
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the destination property value. Normalized destination: the phone number in E.164 on `sms`
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the provenance property value. How the consent was obtained
     * @param value Value to set for the provenance property.
     */
    public void setProvenance(@jakarta.annotation.Nullable final ConfirmationProvenance value) {
        this.backingStore.set("provenance", value);
    }
    /**
     * Sets the source property value. Where the consent was collected; null when the confirmation carries no evidence
     * @param value Value to set for the source property.
     */
    public void setSource(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("source", value);
    }
    /**
     * Sets the wording property value. The consent wording the person was shown; null when the confirmation carries no evidence
     * @param value Value to set for the wording property.
     */
    public void setWording(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("wording", value);
    }
}

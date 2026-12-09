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
 * One fact of a Destination&apos;s Consent history, at the time it occurred. The fields beside the kind are set on the kinds they describe and null on the rest
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConsentHistoryEntry implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConsentHistoryEntry} and sets the default values.
     */
    public ConsentHistoryEntry() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConsentHistoryEntry}
     */
    @jakarta.annotation.Nonnull
    public static ConsentHistoryEntry createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConsentHistoryEntry();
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
     * Gets the brand property value. The brand a Confirmation&apos;s evidence names, as an import or the API brought it; null without one
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getBrand() {
        return this.backingStore.get("brand");
    }
    /**
     * Gets the changedNothing property value. An observation that occurred before the standing state and so changed nothing (ADR 0154): recorded at its own time, with no effect
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getChangedNothing() {
        return this.backingStore.get("changedNothing");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(12);
        deserializerMap.put("brand", (n) -> { this.setBrand(n.getStringValue()); });
        deserializerMap.put("changedNothing", (n) -> { this.setChangedNothing(n.getBooleanValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(ConsentHistoryKind::forValue)); });
        deserializerMap.put("message", (n) -> { this.setMessage(n.getObjectValue(ConsentHistoryEntryMessage::createFromDiscriminatorValue)); });
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("provenance", (n) -> { this.setProvenance(n.getEnumValue(ConfirmationProvenance::forValue)); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getObjectValue(ConsentHistoryEntrySendingSource::createFromDiscriminatorValue)); });
        deserializerMap.put("source", (n) -> { this.setSource(n.getStringValue()); });
        deserializerMap.put("suppressionReason", (n) -> { this.setSuppressionReason(n.getEnumValue(SuppressionReason::forValue)); });
        deserializerMap.put("trackingProvenance", (n) -> { this.setTrackingProvenance(n.getEnumValue(EngagementTrackingProvenance::forValue)); });
        deserializerMap.put("via", (n) -> { this.setVia(n.getEnumValue(OptOutVia::forValue)); });
        deserializerMap.put("wording", (n) -> { this.setWording(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the kind property value. What the fact is
     * @return a {@link ConsentHistoryKind}
     */
    @jakarta.annotation.Nullable
    public ConsentHistoryKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the message property value. The message whose link or button an opt-out used; null when it names none
     * @return a {@link ConsentHistoryEntryMessage}
     */
    @jakarta.annotation.Nullable
    public ConsentHistoryEntryMessage getMessage() {
        return this.backingStore.get("message");
    }
    /**
     * Gets the occurredAt property value. When it occurred
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getOccurredAt() {
        return this.backingStore.get("occurredAt");
    }
    /**
     * Gets the provenance property value. How a Confirmation was obtained; null on every other kind
     * @return a {@link ConfirmationProvenance}
     */
    @jakarta.annotation.Nullable
    public ConfirmationProvenance getProvenance() {
        return this.backingStore.get("provenance");
    }
    /**
     * Gets the sendingSource property value. The Sending source of an opt-out or a return; null on every other kind, and on an email observation that changed nothing, which does not say which
     * @return a {@link ConsentHistoryEntrySendingSource}
     */
    @jakarta.annotation.Nullable
    public ConsentHistoryEntrySendingSource getSendingSource() {
        return this.backingStore.get("sendingSource");
    }
    /**
     * Gets the source property value. Where a Confirmation&apos;s consent was collected, as an import or the API brought it; null without one
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSource() {
        return this.backingStore.get("source");
    }
    /**
     * Gets the suppressionReason property value. Why a Destination was suppressed, on a Suppression made or lifted; null on every other kind
     * @return a {@link SuppressionReason}
     */
    @jakarta.annotation.Nullable
    public SuppressionReason getSuppressionReason() {
        return this.backingStore.get("suppressionReason");
    }
    /**
     * Gets the trackingProvenance property value. Who recorded an Engagement tracking consent; null on every other kind
     * @return a {@link EngagementTrackingProvenance}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingProvenance getTrackingProvenance() {
        return this.backingStore.get("trackingProvenance");
    }
    /**
     * Gets the via property value. How the person stopped, on an opt-out; null on every other kind and on an opt-out that does not say
     * @return a {@link OptOutVia}
     */
    @jakarta.annotation.Nullable
    public OptOutVia getVia() {
        return this.backingStore.get("via");
    }
    /**
     * Gets the wording property value. The consent wording a Confirmation&apos;s evidence carries, as an import or the API brought it; null without one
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
        writer.writeBooleanValue("changedNothing", this.getChangedNothing());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("message", this.getMessage());
        writer.writeOffsetDateTimeValue("occurredAt", this.getOccurredAt());
        writer.writeEnumValue("provenance", this.getProvenance());
        writer.writeObjectValue("sendingSource", this.getSendingSource());
        writer.writeStringValue("source", this.getSource());
        writer.writeEnumValue("suppressionReason", this.getSuppressionReason());
        writer.writeEnumValue("trackingProvenance", this.getTrackingProvenance());
        writer.writeEnumValue("via", this.getVia());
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
     * Sets the brand property value. The brand a Confirmation&apos;s evidence names, as an import or the API brought it; null without one
     * @param value Value to set for the brand property.
     */
    public void setBrand(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("brand", value);
    }
    /**
     * Sets the changedNothing property value. An observation that occurred before the standing state and so changed nothing (ADR 0154): recorded at its own time, with no effect
     * @param value Value to set for the changedNothing property.
     */
    public void setChangedNothing(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("changedNothing", value);
    }
    /**
     * Sets the kind property value. What the fact is
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final ConsentHistoryKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the message property value. The message whose link or button an opt-out used; null when it names none
     * @param value Value to set for the message property.
     */
    public void setMessage(@jakarta.annotation.Nullable final ConsentHistoryEntryMessage value) {
        this.backingStore.set("message", value);
    }
    /**
     * Sets the occurredAt property value. When it occurred
     * @param value Value to set for the occurredAt property.
     */
    public void setOccurredAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("occurredAt", value);
    }
    /**
     * Sets the provenance property value. How a Confirmation was obtained; null on every other kind
     * @param value Value to set for the provenance property.
     */
    public void setProvenance(@jakarta.annotation.Nullable final ConfirmationProvenance value) {
        this.backingStore.set("provenance", value);
    }
    /**
     * Sets the sendingSource property value. The Sending source of an opt-out or a return; null on every other kind, and on an email observation that changed nothing, which does not say which
     * @param value Value to set for the sendingSource property.
     */
    public void setSendingSource(@jakarta.annotation.Nullable final ConsentHistoryEntrySendingSource value) {
        this.backingStore.set("sendingSource", value);
    }
    /**
     * Sets the source property value. Where a Confirmation&apos;s consent was collected, as an import or the API brought it; null without one
     * @param value Value to set for the source property.
     */
    public void setSource(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("source", value);
    }
    /**
     * Sets the suppressionReason property value. Why a Destination was suppressed, on a Suppression made or lifted; null on every other kind
     * @param value Value to set for the suppressionReason property.
     */
    public void setSuppressionReason(@jakarta.annotation.Nullable final SuppressionReason value) {
        this.backingStore.set("suppressionReason", value);
    }
    /**
     * Sets the trackingProvenance property value. Who recorded an Engagement tracking consent; null on every other kind
     * @param value Value to set for the trackingProvenance property.
     */
    public void setTrackingProvenance(@jakarta.annotation.Nullable final EngagementTrackingProvenance value) {
        this.backingStore.set("trackingProvenance", value);
    }
    /**
     * Sets the via property value. How the person stopped, on an opt-out; null on every other kind and on an opt-out that does not say
     * @param value Value to set for the via property.
     */
    public void setVia(@jakarta.annotation.Nullable final OptOutVia value) {
        this.backingStore.set("via", value);
    }
    /**
     * Sets the wording property value. The consent wording a Confirmation&apos;s evidence carries, as an import or the API brought it; null without one
     * @param value Value to set for the wording property.
     */
    public void setWording(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("wording", value);
    }
}

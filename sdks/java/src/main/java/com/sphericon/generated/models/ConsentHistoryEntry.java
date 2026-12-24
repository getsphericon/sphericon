package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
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
     * @return a {@link ConsentHistoryEntryBrand}
     */
    @jakarta.annotation.Nullable
    public ConsentHistoryEntryBrand getBrand() {
        return this.backingStore.get("brand");
    }
    /**
     * Gets the captured property value. Whether a Confirmation, a return or a grant was recorded through a link of a Captured message, so it counts only for sends that a Test inbox captures; false on every other fact
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCaptured() {
        return this.backingStore.get("captured");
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(15);
        deserializerMap.put("brand", (n) -> { this.setBrand(n.getObjectValue(ConsentHistoryEntryBrand::createFromDiscriminatorValue)); });
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getBooleanValue()); });
        deserializerMap.put("changedNothing", (n) -> { this.setChangedNothing(n.getBooleanValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(ConsentHistoryKind::forValue)); });
        deserializerMap.put("liftedRefusal", (n) -> { this.setLiftedRefusal(n.getObjectValue(ConsentHistoryEntryLiftedRefusal::createFromDiscriminatorValue)); });
        deserializerMap.put("message", (n) -> { this.setMessage(n.getObjectValue(OptOutMessage::createFromDiscriminatorValue)); });
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("provenance", (n) -> { this.setProvenance(n.getEnumValue(ConfirmationProvenance::forValue)); });
        deserializerMap.put("returnVia", (n) -> { this.setReturnVia(n.getEnumValue(ConsentReturnVia::forValue)); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getObjectValue(SendingSource::createFromDiscriminatorValue)); });
        deserializerMap.put("source", (n) -> { this.setSource(n.getObjectValue(ConsentHistoryEntrySource::createFromDiscriminatorValue)); });
        deserializerMap.put("suppressionReason", (n) -> { this.setSuppressionReason(n.getEnumValue(SuppressionReason::forValue)); });
        deserializerMap.put("trackingProvenance", (n) -> { this.setTrackingProvenance(n.getEnumValue(EngagementTrackingProvenance::forValue)); });
        deserializerMap.put("via", (n) -> { this.setVia(n.getEnumValue(OptOutVia::forValue)); });
        deserializerMap.put("wording", (n) -> { this.setWording(n.getObjectValue(ConsentHistoryEntryWording::createFromDiscriminatorValue)); });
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
     * Gets the liftedRefusal property value. Whether the keyword Confirmation also lifted an SMS opt-out; null if the proof does not say
     * @return a {@link ConsentHistoryEntryLiftedRefusal}
     */
    @jakarta.annotation.Nullable
    public ConsentHistoryEntryLiftedRefusal getLiftedRefusal() {
        return this.backingStore.get("liftedRefusal");
    }
    /**
     * Gets the message property value. The message whose link or button an opt-out used; null when it names none
     * @return a {@link OptOutMessage}
     */
    @jakarta.annotation.Nullable
    public OptOutMessage getMessage() {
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
     * Gets the returnVia property value. How the opt-out was lifted, if the Event records a return origin
     * @return a {@link ConsentReturnVia}
     */
    @jakarta.annotation.Nullable
    public ConsentReturnVia getReturnVia() {
        return this.backingStore.get("returnVia");
    }
    /**
     * Gets the sendingSource property value. The Sending source of an opt-out or a return; null on every other kind, and on an email observation that changed nothing, which does not say which
     * @return a {@link SendingSource}
     */
    @jakarta.annotation.Nullable
    public SendingSource getSendingSource() {
        return this.backingStore.get("sendingSource");
    }
    /**
     * Gets the source property value. Where a Confirmation&apos;s consent was collected, as an import or the API brought it; null without one
     * @return a {@link ConsentHistoryEntrySource}
     */
    @jakarta.annotation.Nullable
    public ConsentHistoryEntrySource getSource() {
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
     * Gets the via property value. How the person stopped, on an opt-out; on a return `api` where the customer&apos;s server lifted the opt-out (ADR 0270). Null on every other kind and where the Event does not say
     * @return a {@link OptOutVia}
     */
    @jakarta.annotation.Nullable
    public OptOutVia getVia() {
        return this.backingStore.get("via");
    }
    /**
     * Gets the wording property value. The consent wording a Confirmation&apos;s evidence carries, as an import or the API brought it; null without one
     * @return a {@link ConsentHistoryEntryWording}
     */
    @jakarta.annotation.Nullable
    public ConsentHistoryEntryWording getWording() {
        return this.backingStore.get("wording");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("brand", this.getBrand());
        writer.writeBooleanValue("captured", this.getCaptured());
        writer.writeBooleanValue("changedNothing", this.getChangedNothing());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("liftedRefusal", this.getLiftedRefusal());
        writer.writeObjectValue("message", this.getMessage());
        writer.writeOffsetDateTimeValue("occurredAt", this.getOccurredAt());
        writer.writeEnumValue("provenance", this.getProvenance());
        writer.writeEnumValue("returnVia", this.getReturnVia());
        writer.writeObjectValue("sendingSource", this.getSendingSource());
        writer.writeObjectValue("source", this.getSource());
        writer.writeEnumValue("suppressionReason", this.getSuppressionReason());
        writer.writeEnumValue("trackingProvenance", this.getTrackingProvenance());
        writer.writeEnumValue("via", this.getVia());
        writer.writeObjectValue("wording", this.getWording());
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
    public void setBrand(@jakarta.annotation.Nullable final ConsentHistoryEntryBrand value) {
        this.backingStore.set("brand", value);
    }
    /**
     * Sets the captured property value. Whether a Confirmation, a return or a grant was recorded through a link of a Captured message, so it counts only for sends that a Test inbox captures; false on every other fact
     * @param value Value to set for the captured property.
     */
    public void setCaptured(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("captured", value);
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
     * Sets the liftedRefusal property value. Whether the keyword Confirmation also lifted an SMS opt-out; null if the proof does not say
     * @param value Value to set for the liftedRefusal property.
     */
    public void setLiftedRefusal(@jakarta.annotation.Nullable final ConsentHistoryEntryLiftedRefusal value) {
        this.backingStore.set("liftedRefusal", value);
    }
    /**
     * Sets the message property value. The message whose link or button an opt-out used; null when it names none
     * @param value Value to set for the message property.
     */
    public void setMessage(@jakarta.annotation.Nullable final OptOutMessage value) {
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
     * Sets the returnVia property value. How the opt-out was lifted, if the Event records a return origin
     * @param value Value to set for the returnVia property.
     */
    public void setReturnVia(@jakarta.annotation.Nullable final ConsentReturnVia value) {
        this.backingStore.set("returnVia", value);
    }
    /**
     * Sets the sendingSource property value. The Sending source of an opt-out or a return; null on every other kind, and on an email observation that changed nothing, which does not say which
     * @param value Value to set for the sendingSource property.
     */
    public void setSendingSource(@jakarta.annotation.Nullable final SendingSource value) {
        this.backingStore.set("sendingSource", value);
    }
    /**
     * Sets the source property value. Where a Confirmation&apos;s consent was collected, as an import or the API brought it; null without one
     * @param value Value to set for the source property.
     */
    public void setSource(@jakarta.annotation.Nullable final ConsentHistoryEntrySource value) {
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
     * Sets the via property value. How the person stopped, on an opt-out; on a return `api` where the customer&apos;s server lifted the opt-out (ADR 0270). Null on every other kind and where the Event does not say
     * @param value Value to set for the via property.
     */
    public void setVia(@jakarta.annotation.Nullable final OptOutVia value) {
        this.backingStore.set("via", value);
    }
    /**
     * Sets the wording property value. The consent wording a Confirmation&apos;s evidence carries, as an import or the API brought it; null without one
     * @param value Value to set for the wording property.
     */
    public void setWording(@jakarta.annotation.Nullable final ConsentHistoryEntryWording value) {
        this.backingStore.set("wording", value);
    }
    /**
     * Composed type wrapper for classes {@link ConsentHistoryEntryBrandMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConsentHistoryEntryBrand implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConsentHistoryEntryBrand} and sets the default values.
         */
        public ConsentHistoryEntryBrand() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConsentHistoryEntryBrand}
         */
        @jakarta.annotation.Nonnull
        public static ConsentHistoryEntryBrand createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConsentHistoryEntryBrand result = new ConsentHistoryEntryBrand();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setConsentHistoryEntryBrandMember1(new ConsentHistoryEntryBrandMember1());
            }
            return result;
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
         * Gets the ConsentHistoryEntry_brandMember1 property value. Composed type representation for type {@link ConsentHistoryEntryBrandMember1}
         * @return a {@link ConsentHistoryEntryBrandMember1}
         */
        @jakarta.annotation.Nullable
        public ConsentHistoryEntryBrandMember1 getConsentHistoryEntryBrandMember1() {
            return this.backingStore.get("consentHistoryEntryBrandMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConsentHistoryEntryBrandMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConsentHistoryEntryBrandMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getConsentHistoryEntryBrandMember1());
            }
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
         * Sets the ConsentHistoryEntry_brandMember1 property value. Composed type representation for type {@link ConsentHistoryEntryBrandMember1}
         * @param value Value to set for the ConsentHistoryEntry_brandMember1 property.
         */
        public void setConsentHistoryEntryBrandMember1(@jakarta.annotation.Nullable final ConsentHistoryEntryBrandMember1 value) {
            this.backingStore.set("consentHistoryEntryBrandMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link Boolean}, {@link ConsentHistoryEntryLiftedRefusalMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConsentHistoryEntryLiftedRefusal implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConsentHistoryEntryLiftedRefusal} and sets the default values.
         */
        public ConsentHistoryEntryLiftedRefusal() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConsentHistoryEntryLiftedRefusal}
         */
        @jakarta.annotation.Nonnull
        public static ConsentHistoryEntryLiftedRefusal createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConsentHistoryEntryLiftedRefusal result = new ConsentHistoryEntryLiftedRefusal();
            if (parseNode.getBooleanValue() != null) {
                result.setBoolean(parseNode.getBooleanValue());
            } else {
                result.setConsentHistoryEntryLiftedRefusalMember1(new ConsentHistoryEntryLiftedRefusalMember1());
            }
            return result;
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
         * Gets the boolean property value. Composed type representation for type {@link Boolean}
         * @return a {@link Boolean}
         */
        @jakarta.annotation.Nullable
        public Boolean getBoolean() {
            return this.backingStore.get("boolean");
        }
        /**
         * Gets the ConsentHistoryEntry_liftedRefusalMember1 property value. Composed type representation for type {@link ConsentHistoryEntryLiftedRefusalMember1}
         * @return a {@link ConsentHistoryEntryLiftedRefusalMember1}
         */
        @jakarta.annotation.Nullable
        public ConsentHistoryEntryLiftedRefusalMember1 getConsentHistoryEntryLiftedRefusalMember1() {
            return this.backingStore.get("consentHistoryEntryLiftedRefusalMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConsentHistoryEntryLiftedRefusalMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConsentHistoryEntryLiftedRefusalMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getBoolean() != null) {
                writer.writeBooleanValue(null, this.getBoolean());
            } else {
                writer.writeObjectValue(null, this.getConsentHistoryEntryLiftedRefusalMember1());
            }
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
         * Sets the boolean property value. Composed type representation for type {@link Boolean}
         * @param value Value to set for the boolean property.
         */
        public void setBoolean(@jakarta.annotation.Nullable final Boolean value) {
            this.backingStore.set("boolean", value);
        }
        /**
         * Sets the ConsentHistoryEntry_liftedRefusalMember1 property value. Composed type representation for type {@link ConsentHistoryEntryLiftedRefusalMember1}
         * @param value Value to set for the ConsentHistoryEntry_liftedRefusalMember1 property.
         */
        public void setConsentHistoryEntryLiftedRefusalMember1(@jakarta.annotation.Nullable final ConsentHistoryEntryLiftedRefusalMember1 value) {
            this.backingStore.set("consentHistoryEntryLiftedRefusalMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link ConsentHistoryEntrySourceMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConsentHistoryEntrySource implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConsentHistoryEntrySource} and sets the default values.
         */
        public ConsentHistoryEntrySource() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConsentHistoryEntrySource}
         */
        @jakarta.annotation.Nonnull
        public static ConsentHistoryEntrySource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConsentHistoryEntrySource result = new ConsentHistoryEntrySource();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setConsentHistoryEntrySourceMember1(new ConsentHistoryEntrySourceMember1());
            }
            return result;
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
         * Gets the ConsentHistoryEntry_sourceMember1 property value. Composed type representation for type {@link ConsentHistoryEntrySourceMember1}
         * @return a {@link ConsentHistoryEntrySourceMember1}
         */
        @jakarta.annotation.Nullable
        public ConsentHistoryEntrySourceMember1 getConsentHistoryEntrySourceMember1() {
            return this.backingStore.get("consentHistoryEntrySourceMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConsentHistoryEntrySourceMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConsentHistoryEntrySourceMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getConsentHistoryEntrySourceMember1());
            }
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
         * Sets the ConsentHistoryEntry_sourceMember1 property value. Composed type representation for type {@link ConsentHistoryEntrySourceMember1}
         * @param value Value to set for the ConsentHistoryEntry_sourceMember1 property.
         */
        public void setConsentHistoryEntrySourceMember1(@jakarta.annotation.Nullable final ConsentHistoryEntrySourceMember1 value) {
            this.backingStore.set("consentHistoryEntrySourceMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link ConsentHistoryEntryWordingMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConsentHistoryEntryWording implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConsentHistoryEntryWording} and sets the default values.
         */
        public ConsentHistoryEntryWording() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConsentHistoryEntryWording}
         */
        @jakarta.annotation.Nonnull
        public static ConsentHistoryEntryWording createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConsentHistoryEntryWording result = new ConsentHistoryEntryWording();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setConsentHistoryEntryWordingMember1(new ConsentHistoryEntryWordingMember1());
            }
            return result;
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
         * Gets the ConsentHistoryEntry_wordingMember1 property value. Composed type representation for type {@link ConsentHistoryEntryWordingMember1}
         * @return a {@link ConsentHistoryEntryWordingMember1}
         */
        @jakarta.annotation.Nullable
        public ConsentHistoryEntryWordingMember1 getConsentHistoryEntryWordingMember1() {
            return this.backingStore.get("consentHistoryEntryWordingMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConsentHistoryEntryWordingMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConsentHistoryEntryWordingMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getConsentHistoryEntryWordingMember1());
            }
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
         * Sets the ConsentHistoryEntry_wordingMember1 property value. Composed type representation for type {@link ConsentHistoryEntryWordingMember1}
         * @param value Value to set for the ConsentHistoryEntry_wordingMember1 property.
         */
        public void setConsentHistoryEntryWordingMember1(@jakarta.annotation.Nullable final ConsentHistoryEntryWordingMember1 value) {
            this.backingStore.set("consentHistoryEntryWordingMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
}

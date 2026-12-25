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
 * The Confirmation a Destination holds (ADR 0077): when and how it consented, with the evidence an imported one carries
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class DestinationConfirmation implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link DestinationConfirmation} and sets the default values.
     */
    public DestinationConfirmation() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link DestinationConfirmation}
     */
    @jakarta.annotation.Nonnull
    public static DestinationConfirmation createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new DestinationConfirmation();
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
     * Gets the brand property value. The brand the person agreed to hear from, as an import or the API brought it; null when the Confirmation carries no evidence
     * @return a {@link DestinationConfirmationBrand}
     */
    @jakarta.annotation.Nullable
    public DestinationConfirmationBrand getBrand() {
        return this.backingStore.get("brand");
    }
    /**
     * Gets the captured property value. Whether it was given through a link of a Captured message: it then counts only for sends that a Test inbox captures
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCaptured() {
        return this.backingStore.get("captured");
    }
    /**
     * Gets the confirmedAt property value. When the person consented
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getConfirmedAt() {
        return this.backingStore.get("confirmedAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(6);
        deserializerMap.put("brand", (n) -> { this.setBrand(n.getObjectValue(DestinationConfirmationBrand::createFromDiscriminatorValue)); });
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getBooleanValue()); });
        deserializerMap.put("confirmedAt", (n) -> { this.setConfirmedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("provenance", (n) -> { this.setProvenance(n.getEnumValue(ConfirmationProvenance::forValue)); });
        deserializerMap.put("source", (n) -> { this.setSource(n.getObjectValue(DestinationConfirmationSource::createFromDiscriminatorValue)); });
        deserializerMap.put("wording", (n) -> { this.setWording(n.getObjectValue(DestinationConfirmationWording::createFromDiscriminatorValue)); });
        return deserializerMap;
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
     * Gets the source property value. Where the consent was collected, as an import or the API brought it; null when the Confirmation carries no evidence
     * @return a {@link DestinationConfirmationSource}
     */
    @jakarta.annotation.Nullable
    public DestinationConfirmationSource getSource() {
        return this.backingStore.get("source");
    }
    /**
     * Gets the wording property value. The consent wording the person was shown, as an import or the API brought it; null when the Confirmation carries no evidence
     * @return a {@link DestinationConfirmationWording}
     */
    @jakarta.annotation.Nullable
    public DestinationConfirmationWording getWording() {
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
        writer.writeOffsetDateTimeValue("confirmedAt", this.getConfirmedAt());
        writer.writeEnumValue("provenance", this.getProvenance());
        writer.writeObjectValue("source", this.getSource());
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
     * Sets the brand property value. The brand the person agreed to hear from, as an import or the API brought it; null when the Confirmation carries no evidence
     * @param value Value to set for the brand property.
     */
    public void setBrand(@jakarta.annotation.Nullable final DestinationConfirmationBrand value) {
        this.backingStore.set("brand", value);
    }
    /**
     * Sets the captured property value. Whether it was given through a link of a Captured message: it then counts only for sends that a Test inbox captures
     * @param value Value to set for the captured property.
     */
    public void setCaptured(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("captured", value);
    }
    /**
     * Sets the confirmedAt property value. When the person consented
     * @param value Value to set for the confirmedAt property.
     */
    public void setConfirmedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("confirmedAt", value);
    }
    /**
     * Sets the provenance property value. How the consent was obtained
     * @param value Value to set for the provenance property.
     */
    public void setProvenance(@jakarta.annotation.Nullable final ConfirmationProvenance value) {
        this.backingStore.set("provenance", value);
    }
    /**
     * Sets the source property value. Where the consent was collected, as an import or the API brought it; null when the Confirmation carries no evidence
     * @param value Value to set for the source property.
     */
    public void setSource(@jakarta.annotation.Nullable final DestinationConfirmationSource value) {
        this.backingStore.set("source", value);
    }
    /**
     * Sets the wording property value. The consent wording the person was shown, as an import or the API brought it; null when the Confirmation carries no evidence
     * @param value Value to set for the wording property.
     */
    public void setWording(@jakarta.annotation.Nullable final DestinationConfirmationWording value) {
        this.backingStore.set("wording", value);
    }
    /**
     * Composed type wrapper for classes {@link DestinationConfirmationBrandMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class DestinationConfirmationBrand implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link DestinationConfirmationBrand} and sets the default values.
         */
        public DestinationConfirmationBrand() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link DestinationConfirmationBrand}
         */
        @jakarta.annotation.Nonnull
        public static DestinationConfirmationBrand createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final DestinationConfirmationBrand result = new DestinationConfirmationBrand();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setDestinationConfirmationBrandMember1(new DestinationConfirmationBrandMember1());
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
         * Gets the DestinationConfirmation_brandMember1 property value. Composed type representation for type {@link DestinationConfirmationBrandMember1}
         * @return a {@link DestinationConfirmationBrandMember1}
         */
        @jakarta.annotation.Nullable
        public DestinationConfirmationBrandMember1 getDestinationConfirmationBrandMember1() {
            return this.backingStore.get("destinationConfirmationBrandMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getDestinationConfirmationBrandMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getDestinationConfirmationBrandMember1());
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
                writer.writeObjectValue(null, this.getDestinationConfirmationBrandMember1());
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
         * Sets the DestinationConfirmation_brandMember1 property value. Composed type representation for type {@link DestinationConfirmationBrandMember1}
         * @param value Value to set for the DestinationConfirmation_brandMember1 property.
         */
        public void setDestinationConfirmationBrandMember1(@jakarta.annotation.Nullable final DestinationConfirmationBrandMember1 value) {
            this.backingStore.set("destinationConfirmationBrandMember1", value);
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
     * Composed type wrapper for classes {@link DestinationConfirmationSourceMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class DestinationConfirmationSource implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link DestinationConfirmationSource} and sets the default values.
         */
        public DestinationConfirmationSource() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link DestinationConfirmationSource}
         */
        @jakarta.annotation.Nonnull
        public static DestinationConfirmationSource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final DestinationConfirmationSource result = new DestinationConfirmationSource();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setDestinationConfirmationSourceMember1(new DestinationConfirmationSourceMember1());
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
         * Gets the DestinationConfirmation_sourceMember1 property value. Composed type representation for type {@link DestinationConfirmationSourceMember1}
         * @return a {@link DestinationConfirmationSourceMember1}
         */
        @jakarta.annotation.Nullable
        public DestinationConfirmationSourceMember1 getDestinationConfirmationSourceMember1() {
            return this.backingStore.get("destinationConfirmationSourceMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getDestinationConfirmationSourceMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getDestinationConfirmationSourceMember1());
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
                writer.writeObjectValue(null, this.getDestinationConfirmationSourceMember1());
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
         * Sets the DestinationConfirmation_sourceMember1 property value. Composed type representation for type {@link DestinationConfirmationSourceMember1}
         * @param value Value to set for the DestinationConfirmation_sourceMember1 property.
         */
        public void setDestinationConfirmationSourceMember1(@jakarta.annotation.Nullable final DestinationConfirmationSourceMember1 value) {
            this.backingStore.set("destinationConfirmationSourceMember1", value);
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
     * Composed type wrapper for classes {@link DestinationConfirmationWordingMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class DestinationConfirmationWording implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link DestinationConfirmationWording} and sets the default values.
         */
        public DestinationConfirmationWording() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link DestinationConfirmationWording}
         */
        @jakarta.annotation.Nonnull
        public static DestinationConfirmationWording createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final DestinationConfirmationWording result = new DestinationConfirmationWording();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setDestinationConfirmationWordingMember1(new DestinationConfirmationWordingMember1());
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
         * Gets the DestinationConfirmation_wordingMember1 property value. Composed type representation for type {@link DestinationConfirmationWordingMember1}
         * @return a {@link DestinationConfirmationWordingMember1}
         */
        @jakarta.annotation.Nullable
        public DestinationConfirmationWordingMember1 getDestinationConfirmationWordingMember1() {
            return this.backingStore.get("destinationConfirmationWordingMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getDestinationConfirmationWordingMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getDestinationConfirmationWordingMember1());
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
                writer.writeObjectValue(null, this.getDestinationConfirmationWordingMember1());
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
         * Sets the DestinationConfirmation_wordingMember1 property value. Composed type representation for type {@link DestinationConfirmationWordingMember1}
         * @param value Value to set for the DestinationConfirmation_wordingMember1 property.
         */
        public void setDestinationConfirmationWordingMember1(@jakarta.annotation.Nullable final DestinationConfirmationWordingMember1 value) {
            this.backingStore.set("destinationConfirmationWordingMember1", value);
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

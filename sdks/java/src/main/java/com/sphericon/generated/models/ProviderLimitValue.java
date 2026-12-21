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
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * One effective ceiling: the lowest of the set and the reported value, the set one on a tie
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ProviderLimitValue implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ProviderLimitValue} and sets the default values.
     */
    public ProviderLimitValue() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ProviderLimitValue}
     */
    @jakarta.annotation.Nonnull
    public static ProviderLimitValue createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ProviderLimitValue();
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
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(2);
        deserializerMap.put("limit", (n) -> { this.setLimit(n.getObjectValue(ProviderLimitValueLimit::createFromDiscriminatorValue)); });
        deserializerMap.put("source", (n) -> { this.setSource(n.getEnumValue(ProviderLimitSource::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the limit property value. The ceiling in messages; null means this window is not limited
     * @return a {@link ProviderLimitValueLimit}
     */
    @jakarta.annotation.Nullable
    public ProviderLimitValueLimit getLimit() {
        return this.backingStore.get("limit");
    }
    /**
     * Gets the source property value. Where the ceiling comes from; null when there is none
     * @return a {@link ProviderLimitSource}
     */
    @jakarta.annotation.Nullable
    public ProviderLimitSource getSource() {
        return this.backingStore.get("source");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("limit", this.getLimit());
        writer.writeEnumValue("source", this.getSource());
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
     * Sets the limit property value. The ceiling in messages; null means this window is not limited
     * @param value Value to set for the limit property.
     */
    public void setLimit(@jakarta.annotation.Nullable final ProviderLimitValueLimit value) {
        this.backingStore.set("limit", value);
    }
    /**
     * Sets the source property value. Where the ceiling comes from; null when there is none
     * @param value Value to set for the source property.
     */
    public void setSource(@jakarta.annotation.Nullable final ProviderLimitSource value) {
        this.backingStore.set("source", value);
    }
    /**
     * Composed type wrapper for classes {@link Integer}, {@link ProviderLimitValueLimitMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ProviderLimitValueLimit implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ProviderLimitValueLimit} and sets the default values.
         */
        public ProviderLimitValueLimit() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ProviderLimitValueLimit}
         */
        @jakarta.annotation.Nonnull
        public static ProviderLimitValueLimit createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ProviderLimitValueLimit result = new ProviderLimitValueLimit();
            if (parseNode.getIntegerValue() != null) {
                result.setInteger(parseNode.getIntegerValue());
            } else {
                result.setProviderLimitValueLimitMember1(new ProviderLimitValueLimitMember1());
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
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getProviderLimitValueLimitMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getProviderLimitValueLimitMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the integer property value. Composed type representation for type {@link Integer}
         * @return a {@link Integer}
         */
        @jakarta.annotation.Nullable
        public Integer getInteger() {
            return this.backingStore.get("integer");
        }
        /**
         * Gets the ProviderLimitValue_limitMember1 property value. Composed type representation for type {@link ProviderLimitValueLimitMember1}
         * @return a {@link ProviderLimitValueLimitMember1}
         */
        @jakarta.annotation.Nullable
        public ProviderLimitValueLimitMember1 getProviderLimitValueLimitMember1() {
            return this.backingStore.get("providerLimitValueLimitMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getInteger() != null) {
                writer.writeIntegerValue(null, this.getInteger());
            } else {
                writer.writeObjectValue(null, this.getProviderLimitValueLimitMember1());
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
         * Sets the integer property value. Composed type representation for type {@link Integer}
         * @param value Value to set for the integer property.
         */
        public void setInteger(@jakarta.annotation.Nullable final Integer value) {
            this.backingStore.set("integer", value);
        }
        /**
         * Sets the ProviderLimitValue_limitMember1 property value. Composed type representation for type {@link ProviderLimitValueLimitMember1}
         * @param value Value to set for the ProviderLimitValue_limitMember1 property.
         */
        public void setProviderLimitValueLimitMember1(@jakarta.annotation.Nullable final ProviderLimitValueLimitMember1 value) {
            this.backingStore.set("providerLimitValueLimitMember1", value);
        }
    }
}

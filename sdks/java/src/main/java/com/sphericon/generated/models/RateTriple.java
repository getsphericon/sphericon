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
 * A rate as the (numerator, denominator, rate) triple (ADR 0011). The rate is null when it isundefined: when the denominator is zero, and for the Complaint rate while its denominator isunder the volume floor (ADR 0185). An undefined rate is never reported as 0; the counts alwaysshow.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RateTriple implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RateTriple} and sets the default values.
     */
    public RateTriple() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RateTriple}
     */
    @jakarta.annotation.Nonnull
    public static RateTriple createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new RateTriple();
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
     * Gets the denominator property value. The population the rate is over
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getDenominator() {
        return this.backingStore.get("denominator");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(3);
        deserializerMap.put("denominator", (n) -> { this.setDenominator(n.getIntegerValue()); });
        deserializerMap.put("numerator", (n) -> { this.setNumerator(n.getIntegerValue()); });
        deserializerMap.put("rate", (n) -> { this.setRate(n.getObjectValue(RateTripleRate::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the numerator property value. Events counted against the rate
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getNumerator() {
        return this.backingStore.get("numerator");
    }
    /**
     * Gets the rate property value. numerator / denominator, null when the rate is undefined, never reported as 0
     * @return a {@link RateTripleRate}
     */
    @jakarta.annotation.Nullable
    public RateTripleRate getRate() {
        return this.backingStore.get("rate");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeIntegerValue("denominator", this.getDenominator());
        writer.writeIntegerValue("numerator", this.getNumerator());
        writer.writeObjectValue("rate", this.getRate());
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
     * Sets the denominator property value. The population the rate is over
     * @param value Value to set for the denominator property.
     */
    public void setDenominator(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("denominator", value);
    }
    /**
     * Sets the numerator property value. Events counted against the rate
     * @param value Value to set for the numerator property.
     */
    public void setNumerator(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("numerator", value);
    }
    /**
     * Sets the rate property value. numerator / denominator, null when the rate is undefined, never reported as 0
     * @param value Value to set for the rate property.
     */
    public void setRate(@jakarta.annotation.Nullable final RateTripleRate value) {
        this.backingStore.set("rate", value);
    }
    /**
     * Composed type wrapper for classes {@link Double}, {@link RateTripleRateMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class RateTripleRate implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link RateTripleRate} and sets the default values.
         */
        public RateTripleRate() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link RateTripleRate}
         */
        @jakarta.annotation.Nonnull
        public static RateTripleRate createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final RateTripleRate result = new RateTripleRate();
            if (parseNode.getDoubleValue() != null) {
                result.setDouble(parseNode.getDoubleValue());
            } else {
                result.setRateTripleRateMember1(new RateTripleRateMember1());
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
         * Gets the double property value. Composed type representation for type {@link Double}
         * @return a {@link Double}
         */
        @jakarta.annotation.Nullable
        public Double getDouble() {
            return this.backingStore.get("double");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getRateTripleRateMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getRateTripleRateMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the RateTriple_rateMember1 property value. Composed type representation for type {@link RateTripleRateMember1}
         * @return a {@link RateTripleRateMember1}
         */
        @jakarta.annotation.Nullable
        public RateTripleRateMember1 getRateTripleRateMember1() {
            return this.backingStore.get("rateTripleRateMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getDouble() != null) {
                writer.writeDoubleValue(null, this.getDouble());
            } else {
                writer.writeObjectValue(null, this.getRateTripleRateMember1());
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
         * Sets the double property value. Composed type representation for type {@link Double}
         * @param value Value to set for the double property.
         */
        public void setDouble(@jakarta.annotation.Nullable final Double value) {
            this.backingStore.set("double", value);
        }
        /**
         * Sets the RateTriple_rateMember1 property value. Composed type representation for type {@link RateTripleRateMember1}
         * @param value Value to set for the RateTriple_rateMember1 property.
         */
        public void setRateTripleRateMember1(@jakarta.annotation.Nullable final RateTripleRateMember1 value) {
            this.backingStore.set("rateTripleRateMember1", value);
        }
    }
}

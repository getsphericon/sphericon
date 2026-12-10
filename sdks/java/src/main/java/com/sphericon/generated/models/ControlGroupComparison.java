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
 * One figure of a Control group period, for the Control group and for the rest of the Contacts:the difference is the rest&apos;s minus the Control group&apos;s, which is what the marketing adds, withits 95% confidence interval
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ControlGroupComparison implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ControlGroupComparison} and sets the default values.
     */
    public ControlGroupComparison() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ControlGroupComparison}
     */
    @jakarta.annotation.Nonnull
    public static ControlGroupComparison createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ControlGroupComparison();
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
     * Gets the controlGroup property value. The figure over the Contacts of the Control group
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getControlGroup() {
        return this.backingStore.get("controlGroup");
    }
    /**
     * Gets the difference property value. `rest` minus `controlGroup`
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getDifference() {
        return this.backingStore.get("difference");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("controlGroup", (n) -> { this.setControlGroup(n.getDoubleValue()); });
        deserializerMap.put("difference", (n) -> { this.setDifference(n.getDoubleValue()); });
        deserializerMap.put("lower", (n) -> { this.setLower(n.getObjectValue(ControlGroupComparisonLower::createFromDiscriminatorValue)); });
        deserializerMap.put("rest", (n) -> { this.setRest(n.getDoubleValue()); });
        deserializerMap.put("upper", (n) -> { this.setUpper(n.getObjectValue(ControlGroupComparisonUpper::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the lower property value. The lower end of the difference&apos;s 95% confidence interval; null while either group has fewerthan two Contacts
     * @return a {@link ControlGroupComparisonLower}
     */
    @jakarta.annotation.Nullable
    public ControlGroupComparisonLower getLower() {
        return this.backingStore.get("lower");
    }
    /**
     * Gets the rest property value. The figure over every other Contact
     * @return a {@link Double}
     */
    @jakarta.annotation.Nullable
    public Double getRest() {
        return this.backingStore.get("rest");
    }
    /**
     * Gets the upper property value. The upper end of the difference&apos;s 95% confidence interval; null while either group has fewerthan two Contacts
     * @return a {@link ControlGroupComparisonUpper}
     */
    @jakarta.annotation.Nullable
    public ControlGroupComparisonUpper getUpper() {
        return this.backingStore.get("upper");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeDoubleValue("controlGroup", this.getControlGroup());
        writer.writeDoubleValue("difference", this.getDifference());
        writer.writeObjectValue("lower", this.getLower());
        writer.writeDoubleValue("rest", this.getRest());
        writer.writeObjectValue("upper", this.getUpper());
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
     * Sets the controlGroup property value. The figure over the Contacts of the Control group
     * @param value Value to set for the controlGroup property.
     */
    public void setControlGroup(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("controlGroup", value);
    }
    /**
     * Sets the difference property value. `rest` minus `controlGroup`
     * @param value Value to set for the difference property.
     */
    public void setDifference(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("difference", value);
    }
    /**
     * Sets the lower property value. The lower end of the difference&apos;s 95% confidence interval; null while either group has fewerthan two Contacts
     * @param value Value to set for the lower property.
     */
    public void setLower(@jakarta.annotation.Nullable final ControlGroupComparisonLower value) {
        this.backingStore.set("lower", value);
    }
    /**
     * Sets the rest property value. The figure over every other Contact
     * @param value Value to set for the rest property.
     */
    public void setRest(@jakarta.annotation.Nullable final Double value) {
        this.backingStore.set("rest", value);
    }
    /**
     * Sets the upper property value. The upper end of the difference&apos;s 95% confidence interval; null while either group has fewerthan two Contacts
     * @param value Value to set for the upper property.
     */
    public void setUpper(@jakarta.annotation.Nullable final ControlGroupComparisonUpper value) {
        this.backingStore.set("upper", value);
    }
    /**
     * Composed type wrapper for classes {@link ControlGroupComparisonLowerMember1}, {@link Double}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ControlGroupComparisonLower implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ControlGroupComparisonLower} and sets the default values.
         */
        public ControlGroupComparisonLower() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ControlGroupComparisonLower}
         */
        @jakarta.annotation.Nonnull
        public static ControlGroupComparisonLower createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ControlGroupComparisonLower result = new ControlGroupComparisonLower();
            if (parseNode.getDoubleValue() != null) {
                result.setDouble(parseNode.getDoubleValue());
            } else {
                result.setControlGroupComparisonLowerMember1(new ControlGroupComparisonLowerMember1());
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
         * Gets the ControlGroupComparison_lowerMember1 property value. Composed type representation for type {@link ControlGroupComparisonLowerMember1}
         * @return a {@link ControlGroupComparisonLowerMember1}
         */
        @jakarta.annotation.Nullable
        public ControlGroupComparisonLowerMember1 getControlGroupComparisonLowerMember1() {
            return this.backingStore.get("controlGroupComparisonLowerMember1");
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
            if (this.getControlGroupComparisonLowerMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getControlGroupComparisonLowerMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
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
                writer.writeObjectValue(null, this.getControlGroupComparisonLowerMember1());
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
         * Sets the ControlGroupComparison_lowerMember1 property value. Composed type representation for type {@link ControlGroupComparisonLowerMember1}
         * @param value Value to set for the ControlGroupComparison_lowerMember1 property.
         */
        public void setControlGroupComparisonLowerMember1(@jakarta.annotation.Nullable final ControlGroupComparisonLowerMember1 value) {
            this.backingStore.set("controlGroupComparisonLowerMember1", value);
        }
        /**
         * Sets the double property value. Composed type representation for type {@link Double}
         * @param value Value to set for the double property.
         */
        public void setDouble(@jakarta.annotation.Nullable final Double value) {
            this.backingStore.set("double", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link ControlGroupComparisonUpperMember1}, {@link Double}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ControlGroupComparisonUpper implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ControlGroupComparisonUpper} and sets the default values.
         */
        public ControlGroupComparisonUpper() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ControlGroupComparisonUpper}
         */
        @jakarta.annotation.Nonnull
        public static ControlGroupComparisonUpper createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ControlGroupComparisonUpper result = new ControlGroupComparisonUpper();
            if (parseNode.getDoubleValue() != null) {
                result.setDouble(parseNode.getDoubleValue());
            } else {
                result.setControlGroupComparisonUpperMember1(new ControlGroupComparisonUpperMember1());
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
         * Gets the ControlGroupComparison_upperMember1 property value. Composed type representation for type {@link ControlGroupComparisonUpperMember1}
         * @return a {@link ControlGroupComparisonUpperMember1}
         */
        @jakarta.annotation.Nullable
        public ControlGroupComparisonUpperMember1 getControlGroupComparisonUpperMember1() {
            return this.backingStore.get("controlGroupComparisonUpperMember1");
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
            if (this.getControlGroupComparisonUpperMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getControlGroupComparisonUpperMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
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
                writer.writeObjectValue(null, this.getControlGroupComparisonUpperMember1());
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
         * Sets the ControlGroupComparison_upperMember1 property value. Composed type representation for type {@link ControlGroupComparisonUpperMember1}
         * @param value Value to set for the ControlGroupComparison_upperMember1 property.
         */
        public void setControlGroupComparisonUpperMember1(@jakarta.annotation.Nullable final ControlGroupComparisonUpperMember1 value) {
            this.backingStore.set("controlGroupComparisonUpperMember1", value);
        }
        /**
         * Sets the double property value. Composed type representation for type {@link Double}
         * @param value Value to set for the double property.
         */
        public void setDouble(@jakarta.annotation.Nullable final Double value) {
            this.backingStore.set("double", value);
        }
    }
}

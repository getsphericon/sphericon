package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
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
 * Composed type wrapper for classes {@link AttributeLeafInput}, {@link BirthdayLeafInput}, {@link BranchConditionInput}, {@link BranchPropertyLeafInput}, {@link ChannelStateLeafInput}, {@link CustomFieldLeafInput}, {@link EngagementTrackingLeafInput}, {@link EventLeafInput}, {@link OrderLeafInput}, {@link StepMessageLeafInput}, {@link TagLeafInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class BranchConditionNodeInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link BranchConditionNodeInput} and sets the default values.
     */
    public BranchConditionNodeInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link BranchConditionNodeInput}
     */
    @jakarta.annotation.Nonnull
    public static BranchConditionNodeInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final BranchConditionNodeInput result = new BranchConditionNodeInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("attribute".equalsIgnoreCase(mappingValue)) {
                result.setAttributeLeafInput(new AttributeLeafInput());
            } else if ("birthday".equalsIgnoreCase(mappingValue)) {
                result.setBirthdayLeafInput(new BirthdayLeafInput());
            } else if ("group".equalsIgnoreCase(mappingValue)) {
                result.setBranchConditionInput(new BranchConditionInput());
            } else if ("property".equalsIgnoreCase(mappingValue)) {
                result.setBranchPropertyLeafInput(new BranchPropertyLeafInput());
            } else if ("channelState".equalsIgnoreCase(mappingValue)) {
                result.setChannelStateLeafInput(new ChannelStateLeafInput());
            } else if ("customField".equalsIgnoreCase(mappingValue)) {
                result.setCustomFieldLeafInput(new CustomFieldLeafInput());
            } else if ("engagementTracking".equalsIgnoreCase(mappingValue)) {
                result.setEngagementTrackingLeafInput(new EngagementTrackingLeafInput());
            } else if ("event".equalsIgnoreCase(mappingValue)) {
                result.setEventLeafInput(new EventLeafInput());
            } else if ("order".equalsIgnoreCase(mappingValue)) {
                result.setOrderLeafInput(new OrderLeafInput());
            } else if ("stepMessage".equalsIgnoreCase(mappingValue)) {
                result.setStepMessageLeafInput(new StepMessageLeafInput());
            } else if ("tag".equalsIgnoreCase(mappingValue)) {
                result.setTagLeafInput(new TagLeafInput());
            }
        }
        return result;
    }
    /**
     * Gets the AttributeLeafInput property value. Composed type representation for type {@link AttributeLeafInput}
     * @return a {@link AttributeLeafInput}
     */
    @jakarta.annotation.Nullable
    public AttributeLeafInput getAttributeLeafInput() {
        return this.backingStore.get("attributeLeafInput");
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
     * Gets the BirthdayLeafInput property value. Composed type representation for type {@link BirthdayLeafInput}
     * @return a {@link BirthdayLeafInput}
     */
    @jakarta.annotation.Nullable
    public BirthdayLeafInput getBirthdayLeafInput() {
        return this.backingStore.get("birthdayLeafInput");
    }
    /**
     * Gets the BranchConditionInput property value. Composed type representation for type {@link BranchConditionInput}
     * @return a {@link BranchConditionInput}
     */
    @jakarta.annotation.Nullable
    public BranchConditionInput getBranchConditionInput() {
        return this.backingStore.get("branchConditionInput");
    }
    /**
     * Gets the BranchPropertyLeafInput property value. Composed type representation for type {@link BranchPropertyLeafInput}
     * @return a {@link BranchPropertyLeafInput}
     */
    @jakarta.annotation.Nullable
    public BranchPropertyLeafInput getBranchPropertyLeafInput() {
        return this.backingStore.get("branchPropertyLeafInput");
    }
    /**
     * Gets the ChannelStateLeafInput property value. Composed type representation for type {@link ChannelStateLeafInput}
     * @return a {@link ChannelStateLeafInput}
     */
    @jakarta.annotation.Nullable
    public ChannelStateLeafInput getChannelStateLeafInput() {
        return this.backingStore.get("channelStateLeafInput");
    }
    /**
     * Gets the CustomFieldLeafInput property value. Composed type representation for type {@link CustomFieldLeafInput}
     * @return a {@link CustomFieldLeafInput}
     */
    @jakarta.annotation.Nullable
    public CustomFieldLeafInput getCustomFieldLeafInput() {
        return this.backingStore.get("customFieldLeafInput");
    }
    /**
     * Gets the EngagementTrackingLeafInput property value. Composed type representation for type {@link EngagementTrackingLeafInput}
     * @return a {@link EngagementTrackingLeafInput}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingLeafInput getEngagementTrackingLeafInput() {
        return this.backingStore.get("engagementTrackingLeafInput");
    }
    /**
     * Gets the EventLeafInput property value. Composed type representation for type {@link EventLeafInput}
     * @return a {@link EventLeafInput}
     */
    @jakarta.annotation.Nullable
    public EventLeafInput getEventLeafInput() {
        return this.backingStore.get("eventLeafInput");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getAttributeLeafInput() != null) {
            return this.getAttributeLeafInput().getFieldDeserializers();
        } else if (this.getBirthdayLeafInput() != null) {
            return this.getBirthdayLeafInput().getFieldDeserializers();
        } else if (this.getBranchConditionInput() != null) {
            return this.getBranchConditionInput().getFieldDeserializers();
        } else if (this.getBranchPropertyLeafInput() != null) {
            return this.getBranchPropertyLeafInput().getFieldDeserializers();
        } else if (this.getChannelStateLeafInput() != null) {
            return this.getChannelStateLeafInput().getFieldDeserializers();
        } else if (this.getCustomFieldLeafInput() != null) {
            return this.getCustomFieldLeafInput().getFieldDeserializers();
        } else if (this.getEngagementTrackingLeafInput() != null) {
            return this.getEngagementTrackingLeafInput().getFieldDeserializers();
        } else if (this.getEventLeafInput() != null) {
            return this.getEventLeafInput().getFieldDeserializers();
        } else if (this.getOrderLeafInput() != null) {
            return this.getOrderLeafInput().getFieldDeserializers();
        } else if (this.getStepMessageLeafInput() != null) {
            return this.getStepMessageLeafInput().getFieldDeserializers();
        } else if (this.getTagLeafInput() != null) {
            return this.getTagLeafInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the OrderLeafInput property value. Composed type representation for type {@link OrderLeafInput}
     * @return a {@link OrderLeafInput}
     */
    @jakarta.annotation.Nullable
    public OrderLeafInput getOrderLeafInput() {
        return this.backingStore.get("orderLeafInput");
    }
    /**
     * Gets the StepMessageLeafInput property value. Composed type representation for type {@link StepMessageLeafInput}
     * @return a {@link StepMessageLeafInput}
     */
    @jakarta.annotation.Nullable
    public StepMessageLeafInput getStepMessageLeafInput() {
        return this.backingStore.get("stepMessageLeafInput");
    }
    /**
     * Gets the TagLeafInput property value. Composed type representation for type {@link TagLeafInput}
     * @return a {@link TagLeafInput}
     */
    @jakarta.annotation.Nullable
    public TagLeafInput getTagLeafInput() {
        return this.backingStore.get("tagLeafInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getAttributeLeafInput() != null) {
            writer.writeObjectValue(null, this.getAttributeLeafInput());
        } else if (this.getBirthdayLeafInput() != null) {
            writer.writeObjectValue(null, this.getBirthdayLeafInput());
        } else if (this.getBranchConditionInput() != null) {
            writer.writeObjectValue(null, this.getBranchConditionInput());
        } else if (this.getBranchPropertyLeafInput() != null) {
            writer.writeObjectValue(null, this.getBranchPropertyLeafInput());
        } else if (this.getChannelStateLeafInput() != null) {
            writer.writeObjectValue(null, this.getChannelStateLeafInput());
        } else if (this.getCustomFieldLeafInput() != null) {
            writer.writeObjectValue(null, this.getCustomFieldLeafInput());
        } else if (this.getEngagementTrackingLeafInput() != null) {
            writer.writeObjectValue(null, this.getEngagementTrackingLeafInput());
        } else if (this.getEventLeafInput() != null) {
            writer.writeObjectValue(null, this.getEventLeafInput());
        } else if (this.getOrderLeafInput() != null) {
            writer.writeObjectValue(null, this.getOrderLeafInput());
        } else if (this.getStepMessageLeafInput() != null) {
            writer.writeObjectValue(null, this.getStepMessageLeafInput());
        } else if (this.getTagLeafInput() != null) {
            writer.writeObjectValue(null, this.getTagLeafInput());
        }
    }
    /**
     * Sets the AttributeLeafInput property value. Composed type representation for type {@link AttributeLeafInput}
     * @param value Value to set for the AttributeLeafInput property.
     */
    public void setAttributeLeafInput(@jakarta.annotation.Nullable final AttributeLeafInput value) {
        this.backingStore.set("attributeLeafInput", value);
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
     * Sets the BirthdayLeafInput property value. Composed type representation for type {@link BirthdayLeafInput}
     * @param value Value to set for the BirthdayLeafInput property.
     */
    public void setBirthdayLeafInput(@jakarta.annotation.Nullable final BirthdayLeafInput value) {
        this.backingStore.set("birthdayLeafInput", value);
    }
    /**
     * Sets the BranchConditionInput property value. Composed type representation for type {@link BranchConditionInput}
     * @param value Value to set for the BranchConditionInput property.
     */
    public void setBranchConditionInput(@jakarta.annotation.Nullable final BranchConditionInput value) {
        this.backingStore.set("branchConditionInput", value);
    }
    /**
     * Sets the BranchPropertyLeafInput property value. Composed type representation for type {@link BranchPropertyLeafInput}
     * @param value Value to set for the BranchPropertyLeafInput property.
     */
    public void setBranchPropertyLeafInput(@jakarta.annotation.Nullable final BranchPropertyLeafInput value) {
        this.backingStore.set("branchPropertyLeafInput", value);
    }
    /**
     * Sets the ChannelStateLeafInput property value. Composed type representation for type {@link ChannelStateLeafInput}
     * @param value Value to set for the ChannelStateLeafInput property.
     */
    public void setChannelStateLeafInput(@jakarta.annotation.Nullable final ChannelStateLeafInput value) {
        this.backingStore.set("channelStateLeafInput", value);
    }
    /**
     * Sets the CustomFieldLeafInput property value. Composed type representation for type {@link CustomFieldLeafInput}
     * @param value Value to set for the CustomFieldLeafInput property.
     */
    public void setCustomFieldLeafInput(@jakarta.annotation.Nullable final CustomFieldLeafInput value) {
        this.backingStore.set("customFieldLeafInput", value);
    }
    /**
     * Sets the EngagementTrackingLeafInput property value. Composed type representation for type {@link EngagementTrackingLeafInput}
     * @param value Value to set for the EngagementTrackingLeafInput property.
     */
    public void setEngagementTrackingLeafInput(@jakarta.annotation.Nullable final EngagementTrackingLeafInput value) {
        this.backingStore.set("engagementTrackingLeafInput", value);
    }
    /**
     * Sets the EventLeafInput property value. Composed type representation for type {@link EventLeafInput}
     * @param value Value to set for the EventLeafInput property.
     */
    public void setEventLeafInput(@jakarta.annotation.Nullable final EventLeafInput value) {
        this.backingStore.set("eventLeafInput", value);
    }
    /**
     * Sets the OrderLeafInput property value. Composed type representation for type {@link OrderLeafInput}
     * @param value Value to set for the OrderLeafInput property.
     */
    public void setOrderLeafInput(@jakarta.annotation.Nullable final OrderLeafInput value) {
        this.backingStore.set("orderLeafInput", value);
    }
    /**
     * Sets the StepMessageLeafInput property value. Composed type representation for type {@link StepMessageLeafInput}
     * @param value Value to set for the StepMessageLeafInput property.
     */
    public void setStepMessageLeafInput(@jakarta.annotation.Nullable final StepMessageLeafInput value) {
        this.backingStore.set("stepMessageLeafInput", value);
    }
    /**
     * Sets the TagLeafInput property value. Composed type representation for type {@link TagLeafInput}
     * @param value Value to set for the TagLeafInput property.
     */
    public void setTagLeafInput(@jakarta.annotation.Nullable final TagLeafInput value) {
        this.backingStore.set("tagLeafInput", value);
    }
}

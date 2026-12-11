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
 * Composed type wrapper for classes {@link AttributeLeaf}, {@link BirthdayLeaf}, {@link ChannelStateLeaf}, {@link CustomFieldLeaf}, {@link EngagementTrackingLeaf}, {@link EventLeaf}, {@link OrderLeaf}, {@link RuleCondition}, {@link RulePropertyLeaf}, {@link TagLeaf}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class RuleConditionNode implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link RuleConditionNode} and sets the default values.
     */
    public RuleConditionNode() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link RuleConditionNode}
     */
    @jakarta.annotation.Nonnull
    public static RuleConditionNode createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final RuleConditionNode result = new RuleConditionNode();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("attribute".equalsIgnoreCase(mappingValue)) {
                result.setAttributeLeaf(new AttributeLeaf());
            } else if ("birthday".equalsIgnoreCase(mappingValue)) {
                result.setBirthdayLeaf(new BirthdayLeaf());
            } else if ("channelState".equalsIgnoreCase(mappingValue)) {
                result.setChannelStateLeaf(new ChannelStateLeaf());
            } else if ("customField".equalsIgnoreCase(mappingValue)) {
                result.setCustomFieldLeaf(new CustomFieldLeaf());
            } else if ("engagementTracking".equalsIgnoreCase(mappingValue)) {
                result.setEngagementTrackingLeaf(new EngagementTrackingLeaf());
            } else if ("event".equalsIgnoreCase(mappingValue)) {
                result.setEventLeaf(new EventLeaf());
            } else if ("order".equalsIgnoreCase(mappingValue)) {
                result.setOrderLeaf(new OrderLeaf());
            } else if ("group".equalsIgnoreCase(mappingValue)) {
                result.setRuleCondition(new RuleCondition());
            } else if ("property".equalsIgnoreCase(mappingValue)) {
                result.setRulePropertyLeaf(new RulePropertyLeaf());
            } else if ("tag".equalsIgnoreCase(mappingValue)) {
                result.setTagLeaf(new TagLeaf());
            }
        }
        return result;
    }
    /**
     * Gets the AttributeLeaf property value. Composed type representation for type {@link AttributeLeaf}
     * @return a {@link AttributeLeaf}
     */
    @jakarta.annotation.Nullable
    public AttributeLeaf getAttributeLeaf() {
        return this.backingStore.get("attributeLeaf");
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
     * Gets the BirthdayLeaf property value. Composed type representation for type {@link BirthdayLeaf}
     * @return a {@link BirthdayLeaf}
     */
    @jakarta.annotation.Nullable
    public BirthdayLeaf getBirthdayLeaf() {
        return this.backingStore.get("birthdayLeaf");
    }
    /**
     * Gets the ChannelStateLeaf property value. Composed type representation for type {@link ChannelStateLeaf}
     * @return a {@link ChannelStateLeaf}
     */
    @jakarta.annotation.Nullable
    public ChannelStateLeaf getChannelStateLeaf() {
        return this.backingStore.get("channelStateLeaf");
    }
    /**
     * Gets the CustomFieldLeaf property value. Composed type representation for type {@link CustomFieldLeaf}
     * @return a {@link CustomFieldLeaf}
     */
    @jakarta.annotation.Nullable
    public CustomFieldLeaf getCustomFieldLeaf() {
        return this.backingStore.get("customFieldLeaf");
    }
    /**
     * Gets the EngagementTrackingLeaf property value. Composed type representation for type {@link EngagementTrackingLeaf}
     * @return a {@link EngagementTrackingLeaf}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingLeaf getEngagementTrackingLeaf() {
        return this.backingStore.get("engagementTrackingLeaf");
    }
    /**
     * Gets the EventLeaf property value. Composed type representation for type {@link EventLeaf}
     * @return a {@link EventLeaf}
     */
    @jakarta.annotation.Nullable
    public EventLeaf getEventLeaf() {
        return this.backingStore.get("eventLeaf");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        if (this.getAttributeLeaf() != null) {
            return this.getAttributeLeaf().getFieldDeserializers();
        } else if (this.getBirthdayLeaf() != null) {
            return this.getBirthdayLeaf().getFieldDeserializers();
        } else if (this.getChannelStateLeaf() != null) {
            return this.getChannelStateLeaf().getFieldDeserializers();
        } else if (this.getCustomFieldLeaf() != null) {
            return this.getCustomFieldLeaf().getFieldDeserializers();
        } else if (this.getEngagementTrackingLeaf() != null) {
            return this.getEngagementTrackingLeaf().getFieldDeserializers();
        } else if (this.getEventLeaf() != null) {
            return this.getEventLeaf().getFieldDeserializers();
        } else if (this.getOrderLeaf() != null) {
            return this.getOrderLeaf().getFieldDeserializers();
        } else if (this.getRuleCondition() != null) {
            return this.getRuleCondition().getFieldDeserializers();
        } else if (this.getRulePropertyLeaf() != null) {
            return this.getRulePropertyLeaf().getFieldDeserializers();
        } else if (this.getTagLeaf() != null) {
            return this.getTagLeaf().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the OrderLeaf property value. Composed type representation for type {@link OrderLeaf}
     * @return a {@link OrderLeaf}
     */
    @jakarta.annotation.Nullable
    public OrderLeaf getOrderLeaf() {
        return this.backingStore.get("orderLeaf");
    }
    /**
     * Gets the RuleCondition property value. Composed type representation for type {@link RuleCondition}
     * @return a {@link RuleCondition}
     */
    @jakarta.annotation.Nullable
    public RuleCondition getRuleCondition() {
        return this.backingStore.get("ruleCondition");
    }
    /**
     * Gets the RulePropertyLeaf property value. Composed type representation for type {@link RulePropertyLeaf}
     * @return a {@link RulePropertyLeaf}
     */
    @jakarta.annotation.Nullable
    public RulePropertyLeaf getRulePropertyLeaf() {
        return this.backingStore.get("rulePropertyLeaf");
    }
    /**
     * Gets the TagLeaf property value. Composed type representation for type {@link TagLeaf}
     * @return a {@link TagLeaf}
     */
    @jakarta.annotation.Nullable
    public TagLeaf getTagLeaf() {
        return this.backingStore.get("tagLeaf");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getAttributeLeaf() != null) {
            writer.writeObjectValue(null, this.getAttributeLeaf());
        } else if (this.getBirthdayLeaf() != null) {
            writer.writeObjectValue(null, this.getBirthdayLeaf());
        } else if (this.getChannelStateLeaf() != null) {
            writer.writeObjectValue(null, this.getChannelStateLeaf());
        } else if (this.getCustomFieldLeaf() != null) {
            writer.writeObjectValue(null, this.getCustomFieldLeaf());
        } else if (this.getEngagementTrackingLeaf() != null) {
            writer.writeObjectValue(null, this.getEngagementTrackingLeaf());
        } else if (this.getEventLeaf() != null) {
            writer.writeObjectValue(null, this.getEventLeaf());
        } else if (this.getOrderLeaf() != null) {
            writer.writeObjectValue(null, this.getOrderLeaf());
        } else if (this.getRuleCondition() != null) {
            writer.writeObjectValue(null, this.getRuleCondition());
        } else if (this.getRulePropertyLeaf() != null) {
            writer.writeObjectValue(null, this.getRulePropertyLeaf());
        } else if (this.getTagLeaf() != null) {
            writer.writeObjectValue(null, this.getTagLeaf());
        }
    }
    /**
     * Sets the AttributeLeaf property value. Composed type representation for type {@link AttributeLeaf}
     * @param value Value to set for the AttributeLeaf property.
     */
    public void setAttributeLeaf(@jakarta.annotation.Nullable final AttributeLeaf value) {
        this.backingStore.set("attributeLeaf", value);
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
     * Sets the BirthdayLeaf property value. Composed type representation for type {@link BirthdayLeaf}
     * @param value Value to set for the BirthdayLeaf property.
     */
    public void setBirthdayLeaf(@jakarta.annotation.Nullable final BirthdayLeaf value) {
        this.backingStore.set("birthdayLeaf", value);
    }
    /**
     * Sets the ChannelStateLeaf property value. Composed type representation for type {@link ChannelStateLeaf}
     * @param value Value to set for the ChannelStateLeaf property.
     */
    public void setChannelStateLeaf(@jakarta.annotation.Nullable final ChannelStateLeaf value) {
        this.backingStore.set("channelStateLeaf", value);
    }
    /**
     * Sets the CustomFieldLeaf property value. Composed type representation for type {@link CustomFieldLeaf}
     * @param value Value to set for the CustomFieldLeaf property.
     */
    public void setCustomFieldLeaf(@jakarta.annotation.Nullable final CustomFieldLeaf value) {
        this.backingStore.set("customFieldLeaf", value);
    }
    /**
     * Sets the EngagementTrackingLeaf property value. Composed type representation for type {@link EngagementTrackingLeaf}
     * @param value Value to set for the EngagementTrackingLeaf property.
     */
    public void setEngagementTrackingLeaf(@jakarta.annotation.Nullable final EngagementTrackingLeaf value) {
        this.backingStore.set("engagementTrackingLeaf", value);
    }
    /**
     * Sets the EventLeaf property value. Composed type representation for type {@link EventLeaf}
     * @param value Value to set for the EventLeaf property.
     */
    public void setEventLeaf(@jakarta.annotation.Nullable final EventLeaf value) {
        this.backingStore.set("eventLeaf", value);
    }
    /**
     * Sets the OrderLeaf property value. Composed type representation for type {@link OrderLeaf}
     * @param value Value to set for the OrderLeaf property.
     */
    public void setOrderLeaf(@jakarta.annotation.Nullable final OrderLeaf value) {
        this.backingStore.set("orderLeaf", value);
    }
    /**
     * Sets the RuleCondition property value. Composed type representation for type {@link RuleCondition}
     * @param value Value to set for the RuleCondition property.
     */
    public void setRuleCondition(@jakarta.annotation.Nullable final RuleCondition value) {
        this.backingStore.set("ruleCondition", value);
    }
    /**
     * Sets the RulePropertyLeaf property value. Composed type representation for type {@link RulePropertyLeaf}
     * @param value Value to set for the RulePropertyLeaf property.
     */
    public void setRulePropertyLeaf(@jakarta.annotation.Nullable final RulePropertyLeaf value) {
        this.backingStore.set("rulePropertyLeaf", value);
    }
    /**
     * Sets the TagLeaf property value. Composed type representation for type {@link TagLeaf}
     * @param value Value to set for the TagLeaf property.
     */
    public void setTagLeaf(@jakarta.annotation.Nullable final TagLeaf value) {
        this.backingStore.set("tagLeaf", value);
    }
}

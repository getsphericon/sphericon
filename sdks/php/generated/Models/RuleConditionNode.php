<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes AttributeLeaf, BirthdayLeaf, ChannelStateLeaf, CustomFieldLeaf, EngagementTrackingLeaf, EventLeaf, OrderLeaf, RuleCondition, RulePropertyLeaf, TagLeaf
*/
class RuleConditionNode implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RuleConditionNode and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RuleConditionNode
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RuleConditionNode {
        $result = new RuleConditionNode();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('attribute' === $mappingValue) {
                $result->setAttributeLeaf(new AttributeLeaf());
            } else if ('birthday' === $mappingValue) {
                $result->setBirthdayLeaf(new BirthdayLeaf());
            } else if ('channelState' === $mappingValue) {
                $result->setChannelStateLeaf(new ChannelStateLeaf());
            } else if ('customField' === $mappingValue) {
                $result->setCustomFieldLeaf(new CustomFieldLeaf());
            } else if ('engagementTracking' === $mappingValue) {
                $result->setEngagementTrackingLeaf(new EngagementTrackingLeaf());
            } else if ('event' === $mappingValue) {
                $result->setEventLeaf(new EventLeaf());
            } else if ('order' === $mappingValue) {
                $result->setOrderLeaf(new OrderLeaf());
            } else if ('group' === $mappingValue) {
                $result->setRuleCondition(new RuleCondition());
            } else if ('property' === $mappingValue) {
                $result->setRulePropertyLeaf(new RulePropertyLeaf());
            } else if ('tag' === $mappingValue) {
                $result->setTagLeaf(new TagLeaf());
            }
        }
        return $result;
    }

    /**
     * Gets the AttributeLeaf property value. Composed type representation for type AttributeLeaf
     * @return AttributeLeaf|null
    */
    public function getAttributeLeaf(): ?AttributeLeaf {
        $val = $this->getBackingStore()->get('attributeLeaf');
        if (is_null($val) || $val instanceof AttributeLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attributeLeaf'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the BirthdayLeaf property value. Composed type representation for type BirthdayLeaf
     * @return BirthdayLeaf|null
    */
    public function getBirthdayLeaf(): ?BirthdayLeaf {
        $val = $this->getBackingStore()->get('birthdayLeaf');
        if (is_null($val) || $val instanceof BirthdayLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'birthdayLeaf'");
    }

    /**
     * Gets the ChannelStateLeaf property value. Composed type representation for type ChannelStateLeaf
     * @return ChannelStateLeaf|null
    */
    public function getChannelStateLeaf(): ?ChannelStateLeaf {
        $val = $this->getBackingStore()->get('channelStateLeaf');
        if (is_null($val) || $val instanceof ChannelStateLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channelStateLeaf'");
    }

    /**
     * Gets the CustomFieldLeaf property value. Composed type representation for type CustomFieldLeaf
     * @return CustomFieldLeaf|null
    */
    public function getCustomFieldLeaf(): ?CustomFieldLeaf {
        $val = $this->getBackingStore()->get('customFieldLeaf');
        if (is_null($val) || $val instanceof CustomFieldLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customFieldLeaf'");
    }

    /**
     * Gets the EngagementTrackingLeaf property value. Composed type representation for type EngagementTrackingLeaf
     * @return EngagementTrackingLeaf|null
    */
    public function getEngagementTrackingLeaf(): ?EngagementTrackingLeaf {
        $val = $this->getBackingStore()->get('engagementTrackingLeaf');
        if (is_null($val) || $val instanceof EngagementTrackingLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'engagementTrackingLeaf'");
    }

    /**
     * Gets the EventLeaf property value. Composed type representation for type EventLeaf
     * @return EventLeaf|null
    */
    public function getEventLeaf(): ?EventLeaf {
        $val = $this->getBackingStore()->get('eventLeaf');
        if (is_null($val) || $val instanceof EventLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'eventLeaf'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getAttributeLeaf() !== null) {
            return $this->getAttributeLeaf()->getFieldDeserializers();
        } else if ($this->getBirthdayLeaf() !== null) {
            return $this->getBirthdayLeaf()->getFieldDeserializers();
        } else if ($this->getChannelStateLeaf() !== null) {
            return $this->getChannelStateLeaf()->getFieldDeserializers();
        } else if ($this->getCustomFieldLeaf() !== null) {
            return $this->getCustomFieldLeaf()->getFieldDeserializers();
        } else if ($this->getEngagementTrackingLeaf() !== null) {
            return $this->getEngagementTrackingLeaf()->getFieldDeserializers();
        } else if ($this->getEventLeaf() !== null) {
            return $this->getEventLeaf()->getFieldDeserializers();
        } else if ($this->getOrderLeaf() !== null) {
            return $this->getOrderLeaf()->getFieldDeserializers();
        } else if ($this->getRuleCondition() !== null) {
            return $this->getRuleCondition()->getFieldDeserializers();
        } else if ($this->getRulePropertyLeaf() !== null) {
            return $this->getRulePropertyLeaf()->getFieldDeserializers();
        } else if ($this->getTagLeaf() !== null) {
            return $this->getTagLeaf()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the OrderLeaf property value. Composed type representation for type OrderLeaf
     * @return OrderLeaf|null
    */
    public function getOrderLeaf(): ?OrderLeaf {
        $val = $this->getBackingStore()->get('orderLeaf');
        if (is_null($val) || $val instanceof OrderLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orderLeaf'");
    }

    /**
     * Gets the RuleCondition property value. Composed type representation for type RuleCondition
     * @return RuleCondition|null
    */
    public function getRuleCondition(): ?RuleCondition {
        $val = $this->getBackingStore()->get('ruleCondition');
        if (is_null($val) || $val instanceof RuleCondition) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'ruleCondition'");
    }

    /**
     * Gets the RulePropertyLeaf property value. Composed type representation for type RulePropertyLeaf
     * @return RulePropertyLeaf|null
    */
    public function getRulePropertyLeaf(): ?RulePropertyLeaf {
        $val = $this->getBackingStore()->get('rulePropertyLeaf');
        if (is_null($val) || $val instanceof RulePropertyLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'rulePropertyLeaf'");
    }

    /**
     * Gets the TagLeaf property value. Composed type representation for type TagLeaf
     * @return TagLeaf|null
    */
    public function getTagLeaf(): ?TagLeaf {
        $val = $this->getBackingStore()->get('tagLeaf');
        if (is_null($val) || $val instanceof TagLeaf) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tagLeaf'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getAttributeLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getAttributeLeaf());
        } else if ($this->getBirthdayLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getBirthdayLeaf());
        } else if ($this->getChannelStateLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getChannelStateLeaf());
        } else if ($this->getCustomFieldLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getCustomFieldLeaf());
        } else if ($this->getEngagementTrackingLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getEngagementTrackingLeaf());
        } else if ($this->getEventLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getEventLeaf());
        } else if ($this->getOrderLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getOrderLeaf());
        } else if ($this->getRuleCondition() !== null) {
            $writer->writeObjectValue(null, $this->getRuleCondition());
        } else if ($this->getRulePropertyLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getRulePropertyLeaf());
        } else if ($this->getTagLeaf() !== null) {
            $writer->writeObjectValue(null, $this->getTagLeaf());
        }
    }

    /**
     * Sets the AttributeLeaf property value. Composed type representation for type AttributeLeaf
     * @param AttributeLeaf|null $value Value to set for the AttributeLeaf property.
    */
    public function setAttributeLeaf(?AttributeLeaf $value): void {
        $this->getBackingStore()->set('attributeLeaf', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the BirthdayLeaf property value. Composed type representation for type BirthdayLeaf
     * @param BirthdayLeaf|null $value Value to set for the BirthdayLeaf property.
    */
    public function setBirthdayLeaf(?BirthdayLeaf $value): void {
        $this->getBackingStore()->set('birthdayLeaf', $value);
    }

    /**
     * Sets the ChannelStateLeaf property value. Composed type representation for type ChannelStateLeaf
     * @param ChannelStateLeaf|null $value Value to set for the ChannelStateLeaf property.
    */
    public function setChannelStateLeaf(?ChannelStateLeaf $value): void {
        $this->getBackingStore()->set('channelStateLeaf', $value);
    }

    /**
     * Sets the CustomFieldLeaf property value. Composed type representation for type CustomFieldLeaf
     * @param CustomFieldLeaf|null $value Value to set for the CustomFieldLeaf property.
    */
    public function setCustomFieldLeaf(?CustomFieldLeaf $value): void {
        $this->getBackingStore()->set('customFieldLeaf', $value);
    }

    /**
     * Sets the EngagementTrackingLeaf property value. Composed type representation for type EngagementTrackingLeaf
     * @param EngagementTrackingLeaf|null $value Value to set for the EngagementTrackingLeaf property.
    */
    public function setEngagementTrackingLeaf(?EngagementTrackingLeaf $value): void {
        $this->getBackingStore()->set('engagementTrackingLeaf', $value);
    }

    /**
     * Sets the EventLeaf property value. Composed type representation for type EventLeaf
     * @param EventLeaf|null $value Value to set for the EventLeaf property.
    */
    public function setEventLeaf(?EventLeaf $value): void {
        $this->getBackingStore()->set('eventLeaf', $value);
    }

    /**
     * Sets the OrderLeaf property value. Composed type representation for type OrderLeaf
     * @param OrderLeaf|null $value Value to set for the OrderLeaf property.
    */
    public function setOrderLeaf(?OrderLeaf $value): void {
        $this->getBackingStore()->set('orderLeaf', $value);
    }

    /**
     * Sets the RuleCondition property value. Composed type representation for type RuleCondition
     * @param RuleCondition|null $value Value to set for the RuleCondition property.
    */
    public function setRuleCondition(?RuleCondition $value): void {
        $this->getBackingStore()->set('ruleCondition', $value);
    }

    /**
     * Sets the RulePropertyLeaf property value. Composed type representation for type RulePropertyLeaf
     * @param RulePropertyLeaf|null $value Value to set for the RulePropertyLeaf property.
    */
    public function setRulePropertyLeaf(?RulePropertyLeaf $value): void {
        $this->getBackingStore()->set('rulePropertyLeaf', $value);
    }

    /**
     * Sets the TagLeaf property value. Composed type representation for type TagLeaf
     * @param TagLeaf|null $value Value to set for the TagLeaf property.
    */
    public function setTagLeaf(?TagLeaf $value): void {
        $this->getBackingStore()->set('tagLeaf', $value);
    }

}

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
 * Composed type wrapper for classes AttributeLeafInput, BirthdayLeafInput, ChannelStateLeafInput, CustomFieldLeafInput, EngagementTrackingLeafInput, EventLeafInput, OrderLeafInput, TagLeafInput, WaitForEventConditionInput, WaitForEventPropertyLeafInput
*/
class WaitForEventConditionNodeInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitForEventConditionNodeInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitForEventConditionNodeInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitForEventConditionNodeInput {
        $result = new WaitForEventConditionNodeInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('attribute' === $mappingValue) {
                $result->setAttributeLeafInput(new AttributeLeafInput());
            } else if ('birthday' === $mappingValue) {
                $result->setBirthdayLeafInput(new BirthdayLeafInput());
            } else if ('channelState' === $mappingValue) {
                $result->setChannelStateLeafInput(new ChannelStateLeafInput());
            } else if ('customField' === $mappingValue) {
                $result->setCustomFieldLeafInput(new CustomFieldLeafInput());
            } else if ('engagementTracking' === $mappingValue) {
                $result->setEngagementTrackingLeafInput(new EngagementTrackingLeafInput());
            } else if ('event' === $mappingValue) {
                $result->setEventLeafInput(new EventLeafInput());
            } else if ('order' === $mappingValue) {
                $result->setOrderLeafInput(new OrderLeafInput());
            } else if ('tag' === $mappingValue) {
                $result->setTagLeafInput(new TagLeafInput());
            } else if ('group' === $mappingValue) {
                $result->setWaitForEventConditionInput(new WaitForEventConditionInput());
            } else if ('property' === $mappingValue) {
                $result->setWaitForEventPropertyLeafInput(new WaitForEventPropertyLeafInput());
            }
        }
        return $result;
    }

    /**
     * Gets the AttributeLeafInput property value. Composed type representation for type AttributeLeafInput
     * @return AttributeLeafInput|null
    */
    public function getAttributeLeafInput(): ?AttributeLeafInput {
        $val = $this->getBackingStore()->get('attributeLeafInput');
        if (is_null($val) || $val instanceof AttributeLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attributeLeafInput'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the BirthdayLeafInput property value. Composed type representation for type BirthdayLeafInput
     * @return BirthdayLeafInput|null
    */
    public function getBirthdayLeafInput(): ?BirthdayLeafInput {
        $val = $this->getBackingStore()->get('birthdayLeafInput');
        if (is_null($val) || $val instanceof BirthdayLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'birthdayLeafInput'");
    }

    /**
     * Gets the ChannelStateLeafInput property value. Composed type representation for type ChannelStateLeafInput
     * @return ChannelStateLeafInput|null
    */
    public function getChannelStateLeafInput(): ?ChannelStateLeafInput {
        $val = $this->getBackingStore()->get('channelStateLeafInput');
        if (is_null($val) || $val instanceof ChannelStateLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channelStateLeafInput'");
    }

    /**
     * Gets the CustomFieldLeafInput property value. Composed type representation for type CustomFieldLeafInput
     * @return CustomFieldLeafInput|null
    */
    public function getCustomFieldLeafInput(): ?CustomFieldLeafInput {
        $val = $this->getBackingStore()->get('customFieldLeafInput');
        if (is_null($val) || $val instanceof CustomFieldLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customFieldLeafInput'");
    }

    /**
     * Gets the EngagementTrackingLeafInput property value. Composed type representation for type EngagementTrackingLeafInput
     * @return EngagementTrackingLeafInput|null
    */
    public function getEngagementTrackingLeafInput(): ?EngagementTrackingLeafInput {
        $val = $this->getBackingStore()->get('engagementTrackingLeafInput');
        if (is_null($val) || $val instanceof EngagementTrackingLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'engagementTrackingLeafInput'");
    }

    /**
     * Gets the EventLeafInput property value. Composed type representation for type EventLeafInput
     * @return EventLeafInput|null
    */
    public function getEventLeafInput(): ?EventLeafInput {
        $val = $this->getBackingStore()->get('eventLeafInput');
        if (is_null($val) || $val instanceof EventLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'eventLeafInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getAttributeLeafInput() !== null) {
            return $this->getAttributeLeafInput()->getFieldDeserializers();
        } else if ($this->getBirthdayLeafInput() !== null) {
            return $this->getBirthdayLeafInput()->getFieldDeserializers();
        } else if ($this->getChannelStateLeafInput() !== null) {
            return $this->getChannelStateLeafInput()->getFieldDeserializers();
        } else if ($this->getCustomFieldLeafInput() !== null) {
            return $this->getCustomFieldLeafInput()->getFieldDeserializers();
        } else if ($this->getEngagementTrackingLeafInput() !== null) {
            return $this->getEngagementTrackingLeafInput()->getFieldDeserializers();
        } else if ($this->getEventLeafInput() !== null) {
            return $this->getEventLeafInput()->getFieldDeserializers();
        } else if ($this->getOrderLeafInput() !== null) {
            return $this->getOrderLeafInput()->getFieldDeserializers();
        } else if ($this->getTagLeafInput() !== null) {
            return $this->getTagLeafInput()->getFieldDeserializers();
        } else if ($this->getWaitForEventConditionInput() !== null) {
            return $this->getWaitForEventConditionInput()->getFieldDeserializers();
        } else if ($this->getWaitForEventPropertyLeafInput() !== null) {
            return $this->getWaitForEventPropertyLeafInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the OrderLeafInput property value. Composed type representation for type OrderLeafInput
     * @return OrderLeafInput|null
    */
    public function getOrderLeafInput(): ?OrderLeafInput {
        $val = $this->getBackingStore()->get('orderLeafInput');
        if (is_null($val) || $val instanceof OrderLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'orderLeafInput'");
    }

    /**
     * Gets the TagLeafInput property value. Composed type representation for type TagLeafInput
     * @return TagLeafInput|null
    */
    public function getTagLeafInput(): ?TagLeafInput {
        $val = $this->getBackingStore()->get('tagLeafInput');
        if (is_null($val) || $val instanceof TagLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tagLeafInput'");
    }

    /**
     * Gets the WaitForEventConditionInput property value. Composed type representation for type WaitForEventConditionInput
     * @return WaitForEventConditionInput|null
    */
    public function getWaitForEventConditionInput(): ?WaitForEventConditionInput {
        $val = $this->getBackingStore()->get('waitForEventConditionInput');
        if (is_null($val) || $val instanceof WaitForEventConditionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitForEventConditionInput'");
    }

    /**
     * Gets the WaitForEventPropertyLeafInput property value. Composed type representation for type WaitForEventPropertyLeafInput
     * @return WaitForEventPropertyLeafInput|null
    */
    public function getWaitForEventPropertyLeafInput(): ?WaitForEventPropertyLeafInput {
        $val = $this->getBackingStore()->get('waitForEventPropertyLeafInput');
        if (is_null($val) || $val instanceof WaitForEventPropertyLeafInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'waitForEventPropertyLeafInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getAttributeLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getAttributeLeafInput());
        } else if ($this->getBirthdayLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getBirthdayLeafInput());
        } else if ($this->getChannelStateLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getChannelStateLeafInput());
        } else if ($this->getCustomFieldLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getCustomFieldLeafInput());
        } else if ($this->getEngagementTrackingLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getEngagementTrackingLeafInput());
        } else if ($this->getEventLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getEventLeafInput());
        } else if ($this->getOrderLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getOrderLeafInput());
        } else if ($this->getTagLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getTagLeafInput());
        } else if ($this->getWaitForEventConditionInput() !== null) {
            $writer->writeObjectValue(null, $this->getWaitForEventConditionInput());
        } else if ($this->getWaitForEventPropertyLeafInput() !== null) {
            $writer->writeObjectValue(null, $this->getWaitForEventPropertyLeafInput());
        }
    }

    /**
     * Sets the AttributeLeafInput property value. Composed type representation for type AttributeLeafInput
     * @param AttributeLeafInput|null $value Value to set for the AttributeLeafInput property.
    */
    public function setAttributeLeafInput(?AttributeLeafInput $value): void {
        $this->getBackingStore()->set('attributeLeafInput', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the BirthdayLeafInput property value. Composed type representation for type BirthdayLeafInput
     * @param BirthdayLeafInput|null $value Value to set for the BirthdayLeafInput property.
    */
    public function setBirthdayLeafInput(?BirthdayLeafInput $value): void {
        $this->getBackingStore()->set('birthdayLeafInput', $value);
    }

    /**
     * Sets the ChannelStateLeafInput property value. Composed type representation for type ChannelStateLeafInput
     * @param ChannelStateLeafInput|null $value Value to set for the ChannelStateLeafInput property.
    */
    public function setChannelStateLeafInput(?ChannelStateLeafInput $value): void {
        $this->getBackingStore()->set('channelStateLeafInput', $value);
    }

    /**
     * Sets the CustomFieldLeafInput property value. Composed type representation for type CustomFieldLeafInput
     * @param CustomFieldLeafInput|null $value Value to set for the CustomFieldLeafInput property.
    */
    public function setCustomFieldLeafInput(?CustomFieldLeafInput $value): void {
        $this->getBackingStore()->set('customFieldLeafInput', $value);
    }

    /**
     * Sets the EngagementTrackingLeafInput property value. Composed type representation for type EngagementTrackingLeafInput
     * @param EngagementTrackingLeafInput|null $value Value to set for the EngagementTrackingLeafInput property.
    */
    public function setEngagementTrackingLeafInput(?EngagementTrackingLeafInput $value): void {
        $this->getBackingStore()->set('engagementTrackingLeafInput', $value);
    }

    /**
     * Sets the EventLeafInput property value. Composed type representation for type EventLeafInput
     * @param EventLeafInput|null $value Value to set for the EventLeafInput property.
    */
    public function setEventLeafInput(?EventLeafInput $value): void {
        $this->getBackingStore()->set('eventLeafInput', $value);
    }

    /**
     * Sets the OrderLeafInput property value. Composed type representation for type OrderLeafInput
     * @param OrderLeafInput|null $value Value to set for the OrderLeafInput property.
    */
    public function setOrderLeafInput(?OrderLeafInput $value): void {
        $this->getBackingStore()->set('orderLeafInput', $value);
    }

    /**
     * Sets the TagLeafInput property value. Composed type representation for type TagLeafInput
     * @param TagLeafInput|null $value Value to set for the TagLeafInput property.
    */
    public function setTagLeafInput(?TagLeafInput $value): void {
        $this->getBackingStore()->set('tagLeafInput', $value);
    }

    /**
     * Sets the WaitForEventConditionInput property value. Composed type representation for type WaitForEventConditionInput
     * @param WaitForEventConditionInput|null $value Value to set for the WaitForEventConditionInput property.
    */
    public function setWaitForEventConditionInput(?WaitForEventConditionInput $value): void {
        $this->getBackingStore()->set('waitForEventConditionInput', $value);
    }

    /**
     * Sets the WaitForEventPropertyLeafInput property value. Composed type representation for type WaitForEventPropertyLeafInput
     * @param WaitForEventPropertyLeafInput|null $value Value to set for the WaitForEventPropertyLeafInput property.
    */
    public function setWaitForEventPropertyLeafInput(?WaitForEventPropertyLeafInput $value): void {
        $this->getBackingStore()->set('waitForEventPropertyLeafInput', $value);
    }

}

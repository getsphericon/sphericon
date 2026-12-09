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
 * Composed type wrapper for classes EngagementTrackingStateTestInput, PresenceTestInput
*/
class EngagementTrackingTestInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EngagementTrackingTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EngagementTrackingTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EngagementTrackingTestInput {
        $result = new EngagementTrackingTestInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('text' === $mappingValue) {
                $result->setEngagementTrackingStateTestInput(new EngagementTrackingStateTestInput());
            } else if ('presence' === $mappingValue) {
                $result->setPresenceTestInput(new PresenceTestInput());
            }
        }
        return $result;
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the EngagementTrackingStateTestInput property value. Composed type representation for type EngagementTrackingStateTestInput
     * @return EngagementTrackingStateTestInput|null
    */
    public function getEngagementTrackingStateTestInput(): ?EngagementTrackingStateTestInput {
        $val = $this->getBackingStore()->get('engagementTrackingStateTestInput');
        if (is_null($val) || $val instanceof EngagementTrackingStateTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'engagementTrackingStateTestInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getEngagementTrackingStateTestInput() !== null) {
            return $this->getEngagementTrackingStateTestInput()->getFieldDeserializers();
        } else if ($this->getPresenceTestInput() !== null) {
            return $this->getPresenceTestInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the PresenceTestInput property value. Composed type representation for type PresenceTestInput
     * @return PresenceTestInput|null
    */
    public function getPresenceTestInput(): ?PresenceTestInput {
        $val = $this->getBackingStore()->get('presenceTestInput');
        if (is_null($val) || $val instanceof PresenceTestInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'presenceTestInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getEngagementTrackingStateTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getEngagementTrackingStateTestInput());
        } else if ($this->getPresenceTestInput() !== null) {
            $writer->writeObjectValue(null, $this->getPresenceTestInput());
        }
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the EngagementTrackingStateTestInput property value. Composed type representation for type EngagementTrackingStateTestInput
     * @param EngagementTrackingStateTestInput|null $value Value to set for the EngagementTrackingStateTestInput property.
    */
    public function setEngagementTrackingStateTestInput(?EngagementTrackingStateTestInput $value): void {
        $this->getBackingStore()->set('engagementTrackingStateTestInput', $value);
    }

    /**
     * Sets the PresenceTestInput property value. Composed type representation for type PresenceTestInput
     * @param PresenceTestInput|null $value Value to set for the PresenceTestInput property.
    */
    public function setPresenceTestInput(?PresenceTestInput $value): void {
        $this->getBackingStore()->set('presenceTestInput', $value);
    }

}

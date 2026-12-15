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
 * Composed type wrapper for classes LocalTimeScheduleInput, MomentScheduleInput
*/
class BroadcastScheduleInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BroadcastScheduleInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BroadcastScheduleInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BroadcastScheduleInput {
        $result = new BroadcastScheduleInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('localTime' === $mappingValue) {
                $result->setLocalTimeScheduleInput(new LocalTimeScheduleInput());
            } else if ('moment' === $mappingValue) {
                $result->setMomentScheduleInput(new MomentScheduleInput());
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getLocalTimeScheduleInput() !== null) {
            return $this->getLocalTimeScheduleInput()->getFieldDeserializers();
        } else if ($this->getMomentScheduleInput() !== null) {
            return $this->getMomentScheduleInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the LocalTimeScheduleInput property value. Composed type representation for type LocalTimeScheduleInput
     * @return LocalTimeScheduleInput|null
    */
    public function getLocalTimeScheduleInput(): ?LocalTimeScheduleInput {
        $val = $this->getBackingStore()->get('localTimeScheduleInput');
        if (is_null($val) || $val instanceof LocalTimeScheduleInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'localTimeScheduleInput'");
    }

    /**
     * Gets the MomentScheduleInput property value. Composed type representation for type MomentScheduleInput
     * @return MomentScheduleInput|null
    */
    public function getMomentScheduleInput(): ?MomentScheduleInput {
        $val = $this->getBackingStore()->get('momentScheduleInput');
        if (is_null($val) || $val instanceof MomentScheduleInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'momentScheduleInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getLocalTimeScheduleInput() !== null) {
            $writer->writeObjectValue(null, $this->getLocalTimeScheduleInput());
        } else if ($this->getMomentScheduleInput() !== null) {
            $writer->writeObjectValue(null, $this->getMomentScheduleInput());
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
     * Sets the LocalTimeScheduleInput property value. Composed type representation for type LocalTimeScheduleInput
     * @param LocalTimeScheduleInput|null $value Value to set for the LocalTimeScheduleInput property.
    */
    public function setLocalTimeScheduleInput(?LocalTimeScheduleInput $value): void {
        $this->getBackingStore()->set('localTimeScheduleInput', $value);
    }

    /**
     * Sets the MomentScheduleInput property value. Composed type representation for type MomentScheduleInput
     * @param MomentScheduleInput|null $value Value to set for the MomentScheduleInput property.
    */
    public function setMomentScheduleInput(?MomentScheduleInput $value): void {
        $this->getBackingStore()->set('momentScheduleInput', $value);
    }

}

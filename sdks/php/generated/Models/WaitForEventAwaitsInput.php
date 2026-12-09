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
 * Composed type wrapper for classes AwaitedEventInput, AwaitedMessageInput
*/
class WaitForEventAwaitsInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitForEventAwaitsInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitForEventAwaitsInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitForEventAwaitsInput {
        $result = new WaitForEventAwaitsInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('event' === $mappingValue) {
                $result->setAwaitedEventInput(new AwaitedEventInput());
            } else if ('message' === $mappingValue) {
                $result->setAwaitedMessageInput(new AwaitedMessageInput());
            }
        }
        return $result;
    }

    /**
     * Gets the AwaitedEventInput property value. Composed type representation for type AwaitedEventInput
     * @return AwaitedEventInput|null
    */
    public function getAwaitedEventInput(): ?AwaitedEventInput {
        $val = $this->getBackingStore()->get('awaitedEventInput');
        if (is_null($val) || $val instanceof AwaitedEventInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'awaitedEventInput'");
    }

    /**
     * Gets the AwaitedMessageInput property value. Composed type representation for type AwaitedMessageInput
     * @return AwaitedMessageInput|null
    */
    public function getAwaitedMessageInput(): ?AwaitedMessageInput {
        $val = $this->getBackingStore()->get('awaitedMessageInput');
        if (is_null($val) || $val instanceof AwaitedMessageInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'awaitedMessageInput'");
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
        if ($this->getAwaitedEventInput() !== null) {
            return $this->getAwaitedEventInput()->getFieldDeserializers();
        } else if ($this->getAwaitedMessageInput() !== null) {
            return $this->getAwaitedMessageInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getAwaitedEventInput() !== null) {
            $writer->writeObjectValue(null, $this->getAwaitedEventInput());
        } else if ($this->getAwaitedMessageInput() !== null) {
            $writer->writeObjectValue(null, $this->getAwaitedMessageInput());
        }
    }

    /**
     * Sets the AwaitedEventInput property value. Composed type representation for type AwaitedEventInput
     * @param AwaitedEventInput|null $value Value to set for the AwaitedEventInput property.
    */
    public function setAwaitedEventInput(?AwaitedEventInput $value): void {
        $this->getBackingStore()->set('awaitedEventInput', $value);
    }

    /**
     * Sets the AwaitedMessageInput property value. Composed type representation for type AwaitedMessageInput
     * @param AwaitedMessageInput|null $value Value to set for the AwaitedMessageInput property.
    */
    public function setAwaitedMessageInput(?AwaitedMessageInput $value): void {
        $this->getBackingStore()->set('awaitedMessageInput', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

}

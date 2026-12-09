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
 * Composed type wrapper for classes AwaitedEvent, AwaitedMessage
*/
class WaitForEventAwaits implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitForEventAwaits and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitForEventAwaits
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitForEventAwaits {
        $result = new WaitForEventAwaits();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('event' === $mappingValue) {
                $result->setAwaitedEvent(new AwaitedEvent());
            } else if ('message' === $mappingValue) {
                $result->setAwaitedMessage(new AwaitedMessage());
            }
        }
        return $result;
    }

    /**
     * Gets the AwaitedEvent property value. Composed type representation for type AwaitedEvent
     * @return AwaitedEvent|null
    */
    public function getAwaitedEvent(): ?AwaitedEvent {
        $val = $this->getBackingStore()->get('awaitedEvent');
        if (is_null($val) || $val instanceof AwaitedEvent) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'awaitedEvent'");
    }

    /**
     * Gets the AwaitedMessage property value. Composed type representation for type AwaitedMessage
     * @return AwaitedMessage|null
    */
    public function getAwaitedMessage(): ?AwaitedMessage {
        $val = $this->getBackingStore()->get('awaitedMessage');
        if (is_null($val) || $val instanceof AwaitedMessage) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'awaitedMessage'");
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
        if ($this->getAwaitedEvent() !== null) {
            return $this->getAwaitedEvent()->getFieldDeserializers();
        } else if ($this->getAwaitedMessage() !== null) {
            return $this->getAwaitedMessage()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getAwaitedEvent() !== null) {
            $writer->writeObjectValue(null, $this->getAwaitedEvent());
        } else if ($this->getAwaitedMessage() !== null) {
            $writer->writeObjectValue(null, $this->getAwaitedMessage());
        }
    }

    /**
     * Sets the AwaitedEvent property value. Composed type representation for type AwaitedEvent
     * @param AwaitedEvent|null $value Value to set for the AwaitedEvent property.
    */
    public function setAwaitedEvent(?AwaitedEvent $value): void {
        $this->getBackingStore()->set('awaitedEvent', $value);
    }

    /**
     * Sets the AwaitedMessage property value. Composed type representation for type AwaitedMessage
     * @param AwaitedMessage|null $value Value to set for the AwaitedMessage property.
    */
    public function setAwaitedMessage(?AwaitedMessage $value): void {
        $this->getBackingStore()->set('awaitedMessage', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

}

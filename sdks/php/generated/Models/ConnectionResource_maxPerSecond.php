<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\ParseNodeHelper;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes ConnectionResource_maxPerSecondMember1, int
*/
class ConnectionResource_maxPerSecond implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConnectionResource_maxPerSecond and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConnectionResource_maxPerSecond
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConnectionResource_maxPerSecond {
        $result = new ConnectionResource_maxPerSecond();
        if ($parseNode->getIntegerValue() !== null) {
            $result->setInteger($parseNode->getIntegerValue());
        } else {
            $result->setConnectionResourceMaxPerSecondMember1(new ConnectionResource_maxPerSecondMember1());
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
     * Gets the ConnectionResource_maxPerSecondMember1 property value. Composed type representation for type ConnectionResource_maxPerSecondMember1
     * @return ConnectionResource_maxPerSecondMember1|null
    */
    public function getConnectionResourceMaxPerSecondMember1(): ?ConnectionResource_maxPerSecondMember1 {
        $val = $this->getBackingStore()->get('connectionResource_maxPerSecondMember1');
        if (is_null($val) || $val instanceof ConnectionResource_maxPerSecondMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'connectionResource_maxPerSecondMember1'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getConnectionResourceMaxPerSecondMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getConnectionResourceMaxPerSecondMember1());
        }
        return [];
    }

    /**
     * Gets the integer property value. Composed type representation for type int
     * @return int|null
    */
    public function getInteger(): ?int {
        $val = $this->getBackingStore()->get('integer');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integer'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getInteger() !== null) {
            $writer->writeIntegerValue(null, $this->getInteger());
        } else {
            $writer->writeObjectValue(null, $this->getConnectionResourceMaxPerSecondMember1());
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
     * Sets the ConnectionResource_maxPerSecondMember1 property value. Composed type representation for type ConnectionResource_maxPerSecondMember1
     * @param ConnectionResource_maxPerSecondMember1|null $value Value to set for the ConnectionResource_maxPerSecondMember1 property.
    */
    public function setConnectionResourceMaxPerSecondMember1(?ConnectionResource_maxPerSecondMember1 $value): void {
        $this->getBackingStore()->set('connectionResource_maxPerSecondMember1', $value);
    }

    /**
     * Sets the integer property value. Composed type representation for type int
     * @param int|null $value Value to set for the integer property.
    */
    public function setInteger(?int $value): void {
        $this->getBackingStore()->set('integer', $value);
    }

}

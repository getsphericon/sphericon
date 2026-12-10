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
 * Composed type wrapper for classes BroadcastReport_bouncedCountMember1, int
*/
class BroadcastReport_bouncedCount implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BroadcastReport_bouncedCount and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BroadcastReport_bouncedCount
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BroadcastReport_bouncedCount {
        $result = new BroadcastReport_bouncedCount();
        if ($parseNode->getIntegerValue() !== null) {
            $result->setInteger($parseNode->getIntegerValue());
        } else {
            $result->setBroadcastReportBouncedCountMember1(new BroadcastReport_bouncedCountMember1());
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
     * Gets the BroadcastReport_bouncedCountMember1 property value. Composed type representation for type BroadcastReport_bouncedCountMember1
     * @return BroadcastReport_bouncedCountMember1|null
    */
    public function getBroadcastReportBouncedCountMember1(): ?BroadcastReport_bouncedCountMember1 {
        $val = $this->getBackingStore()->get('broadcastReport_bouncedCountMember1');
        if (is_null($val) || $val instanceof BroadcastReport_bouncedCountMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'broadcastReport_bouncedCountMember1'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getBroadcastReportBouncedCountMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getBroadcastReportBouncedCountMember1());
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
            $writer->writeObjectValue(null, $this->getBroadcastReportBouncedCountMember1());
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
     * Sets the BroadcastReport_bouncedCountMember1 property value. Composed type representation for type BroadcastReport_bouncedCountMember1
     * @param BroadcastReport_bouncedCountMember1|null $value Value to set for the BroadcastReport_bouncedCountMember1 property.
    */
    public function setBroadcastReportBouncedCountMember1(?BroadcastReport_bouncedCountMember1 $value): void {
        $this->getBackingStore()->set('broadcastReport_bouncedCountMember1', $value);
    }

    /**
     * Sets the integer property value. Composed type representation for type int
     * @param int|null $value Value to set for the integer property.
    */
    public function setInteger(?int $value): void {
        $this->getBackingStore()->set('integer', $value);
    }

}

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
 * Composed type wrapper for classes BroadcastReport_singleZoneCountMember1, int
*/
class BroadcastReport_singleZoneCount implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new BroadcastReport_singleZoneCount and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return BroadcastReport_singleZoneCount
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): BroadcastReport_singleZoneCount {
        $result = new BroadcastReport_singleZoneCount();
        if ($parseNode->getIntegerValue() !== null) {
            $result->setInteger($parseNode->getIntegerValue());
        } else {
            $result->setBroadcastReportSingleZoneCountMember1(new BroadcastReport_singleZoneCountMember1());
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
     * Gets the BroadcastReport_singleZoneCountMember1 property value. Composed type representation for type BroadcastReport_singleZoneCountMember1
     * @return BroadcastReport_singleZoneCountMember1|null
    */
    public function getBroadcastReportSingleZoneCountMember1(): ?BroadcastReport_singleZoneCountMember1 {
        $val = $this->getBackingStore()->get('broadcastReport_singleZoneCountMember1');
        if (is_null($val) || $val instanceof BroadcastReport_singleZoneCountMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'broadcastReport_singleZoneCountMember1'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getBroadcastReportSingleZoneCountMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getBroadcastReportSingleZoneCountMember1());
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
            $writer->writeObjectValue(null, $this->getBroadcastReportSingleZoneCountMember1());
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
     * Sets the BroadcastReport_singleZoneCountMember1 property value. Composed type representation for type BroadcastReport_singleZoneCountMember1
     * @param BroadcastReport_singleZoneCountMember1|null $value Value to set for the BroadcastReport_singleZoneCountMember1 property.
    */
    public function setBroadcastReportSingleZoneCountMember1(?BroadcastReport_singleZoneCountMember1 $value): void {
        $this->getBackingStore()->set('broadcastReport_singleZoneCountMember1', $value);
    }

    /**
     * Sets the integer property value. Composed type representation for type int
     * @param int|null $value Value to set for the integer property.
    */
    public function setInteger(?int $value): void {
        $this->getBackingStore()->set('integer', $value);
    }

}

<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\Date;

/**
 * A test of a moment: before or after a calendar day. The day begins and ends in the workspace'stime zone, where a date without a time, or a date-time without a UTC offset, is read too; abirthday is a date, compared with the day as one. A missing value, or one that is neither a datenor a date-time, fails it.
*/
class MomentTest implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new MomentTest and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return MomentTest
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): MomentTest {
        return new MomentTest();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the day property value. The calendar day compared with
     * @return Date|null
    */
    public function getDay(): ?Date {
        $val = $this->getBackingStore()->get('day');
        if (is_null($val) || $val instanceof Date) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'day'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'day' => fn(ParseNode $n) => $o->setDay($n->getDateValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(MomentTest_kind::class)),
            'operator' => fn(ParseNode $n) => $o->setOperator($n->getEnumValue(MomentOperator::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return MomentTest_kind|null
    */
    public function getKind(): ?MomentTest_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof MomentTest_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the operator property value. Which side of `day` the moment is on
     * @return MomentOperator|null
    */
    public function getOperator(): ?MomentOperator {
        $val = $this->getBackingStore()->get('operator');
        if (is_null($val) || $val instanceof MomentOperator) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'operator'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeDateValue('day', $this->getDay());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeEnumValue('operator', $this->getOperator());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the day property value. The calendar day compared with
     * @param Date|null $value Value to set for the day property.
    */
    public function setDay(?Date $value): void {
        $this->getBackingStore()->set('day', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param MomentTest_kind|null $value Value to set for the kind property.
    */
    public function setKind(?MomentTest_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the operator property value. Which side of `day` the moment is on
     * @param MomentOperator|null $value Value to set for the operator property.
    */
    public function setOperator(?MomentOperator $value): void {
        $this->getBackingStore()->set('operator', $value);
    }

}

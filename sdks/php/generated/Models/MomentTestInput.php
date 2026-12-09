<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of a moment: before or after `at`. Only a date-time with a UTC offset is a moment: amissing value, a date without a time, a date-time without an offset or a value that is not adate-time fails it.
*/
class MomentTestInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new MomentTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return MomentTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): MomentTestInput {
        return new MomentTestInput();
    }

    /**
     * Gets the at property value. The moment compared with
     * @return DateTime|null
    */
    public function getAt(): ?DateTime {
        $val = $this->getBackingStore()->get('at');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'at'");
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
        $o = $this;
        return  [
            'at' => fn(ParseNode $n) => $o->setAt($n->getDateTimeValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(MomentTestInput_kind::class)),
            'operator' => fn(ParseNode $n) => $o->setOperator($n->getEnumValue(MomentOperator::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return MomentTestInput_kind|null
    */
    public function getKind(): ?MomentTestInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof MomentTestInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the operator property value. Which side of `at` the moment is on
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
        $writer->writeDateTimeValue('at', $this->getAt());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeEnumValue('operator', $this->getOperator());
    }

    /**
     * Sets the at property value. The moment compared with
     * @param DateTime|null $value Value to set for the at property.
    */
    public function setAt(?DateTime $value): void {
        $this->getBackingStore()->set('at', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the kind property value. The kind property
     * @param MomentTestInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?MomentTestInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the operator property value. Which side of `at` the moment is on
     * @param MomentOperator|null $value Value to set for the operator property.
    */
    public function setOperator(?MomentOperator $value): void {
        $this->getBackingStore()->set('operator', $value);
    }

}

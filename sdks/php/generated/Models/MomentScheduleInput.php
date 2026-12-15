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
 * The moment form of a request's schedule, as an absolute instant
*/
class MomentScheduleInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new MomentScheduleInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return MomentScheduleInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): MomentScheduleInput {
        return new MomentScheduleInput();
    }

    /**
     * Gets the at property value. The instant the broadcast should be sent at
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(MomentScheduleInput_kind::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return MomentScheduleInput_kind|null
    */
    public function getKind(): ?MomentScheduleInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof MomentScheduleInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeDateTimeValue('at', $this->getAt());
        $writer->writeEnumValue('kind', $this->getKind());
    }

    /**
     * Sets the at property value. The instant the broadcast should be sent at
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
     * @param MomentScheduleInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?MomentScheduleInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}

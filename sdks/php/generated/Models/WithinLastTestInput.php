<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of a moment: within the last `days` days up to now, so a moment still to come is notwithin. A moment is read as for the moment test.
*/
class WithinLastTestInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WithinLastTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WithinLastTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WithinLastTestInput {
        return new WithinLastTestInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the days property value. The window, in days back from now
     * @return int|null
    */
    public function getDays(): ?int {
        $val = $this->getBackingStore()->get('days');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'days'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'days' => fn(ParseNode $n) => $o->setDays($n->getIntegerValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(WithinLastTestInput_kind::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return WithinLastTestInput_kind|null
    */
    public function getKind(): ?WithinLastTestInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof WithinLastTestInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('days', $this->getDays());
        $writer->writeEnumValue('kind', $this->getKind());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the days property value. The window, in days back from now
     * @param int|null $value Value to set for the days property.
    */
    public function setDays(?int $value): void {
        $this->getBackingStore()->set('days', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param WithinLastTestInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?WithinLastTestInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}

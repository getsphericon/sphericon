<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Step that waits before the next one, as a request writes it
*/
class WaitStepInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitStepInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitStepInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitStepInput {
        return new WaitStepInput();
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
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'seconds' => fn(ParseNode $n) => $o->setSeconds($n->getIntegerValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(WaitStepInput_type::class)),
        ];
    }

    /**
     * Gets the id property value. The Step's id; omitted, the Step is given one
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the seconds property value. Delay before the next Step, in seconds
     * @return int|null
    */
    public function getSeconds(): ?int {
        $val = $this->getBackingStore()->get('seconds');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'seconds'");
    }

    /**
     * Gets the type property value. The type property
     * @return WaitStepInput_type|null
    */
    public function getType(): ?WaitStepInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof WaitStepInput_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('id', $this->getId());
        $writer->writeIntegerValue('seconds', $this->getSeconds());
        $writer->writeEnumValue('type', $this->getType());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the id property value. The Step's id; omitted, the Step is given one
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the seconds property value. Delay before the next Step, in seconds
     * @param int|null $value Value to set for the seconds property.
    */
    public function setSeconds(?int $value): void {
        $this->getBackingStore()->set('seconds', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param WaitStepInput_type|null $value Value to set for the type property.
    */
    public function setType(?WaitStepInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}

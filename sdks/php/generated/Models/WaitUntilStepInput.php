<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Step that holds the Enrollment until a calendar moment, as a request writes it
*/
class WaitUntilStepInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WaitUntilStepInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WaitUntilStepInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WaitUntilStepInput {
        return new WaitUntilStepInput();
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
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(WaitUntilStepInput_type::class)),
            'until' => fn(ParseNode $n) => $o->setUntil($n->getObjectValue([WaitUntilMomentInput::class, 'createFromDiscriminatorValue'])),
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
     * Gets the type property value. The type property
     * @return WaitUntilStepInput_type|null
    */
    public function getType(): ?WaitUntilStepInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof WaitUntilStepInput_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the until property value. The moment the Enrollment waits for
     * @return WaitUntilMomentInput|null
    */
    public function getUntil(): ?WaitUntilMomentInput {
        $val = $this->getBackingStore()->get('until');
        if (is_null($val) || $val instanceof WaitUntilMomentInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'until'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('id', $this->getId());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeObjectValue('until', $this->getUntil());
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
     * Sets the type property value. The type property
     * @param WaitUntilStepInput_type|null $value Value to set for the type property.
    */
    public function setType(?WaitUntilStepInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the until property value. The moment the Enrollment waits for
     * @param WaitUntilMomentInput|null $value Value to set for the until property.
    */
    public function setUntil(?WaitUntilMomentInput $value): void {
        $this->getBackingStore()->set('until', $value);
    }

}

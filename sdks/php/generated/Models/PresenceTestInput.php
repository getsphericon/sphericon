<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A test of whether a value is set at all
*/
class PresenceTestInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new PresenceTestInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return PresenceTestInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): PresenceTestInput {
        return new PresenceTestInput();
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
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(PresenceTestInput_kind::class)),
            'operator' => fn(ParseNode $n) => $o->setOperator($n->getEnumValue(PresenceOperator::class)),
        ];
    }

    /**
     * Gets the kind property value. The kind property
     * @return PresenceTestInput_kind|null
    */
    public function getKind(): ?PresenceTestInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof PresenceTestInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the operator property value. Set or not set
     * @return PresenceOperator|null
    */
    public function getOperator(): ?PresenceOperator {
        $val = $this->getBackingStore()->get('operator');
        if (is_null($val) || $val instanceof PresenceOperator) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'operator'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeEnumValue('operator', $this->getOperator());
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
     * @param PresenceTestInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?PresenceTestInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the operator property value. Set or not set
     * @param PresenceOperator|null $value Value to set for the operator property.
    */
    public function setOperator(?PresenceOperator $value): void {
        $this->getBackingStore()->set('operator', $value);
    }

}

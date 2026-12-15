<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * An Action that removes a Tag, as a request writes it
*/
class RemoveTagActionInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RemoveTagActionInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RemoveTagActionInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RemoveTagActionInput {
        return new RemoveTagActionInput();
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
            'tag' => fn(ParseNode $n) => $o->setTag($n->getStringValue()),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(RemoveTagActionInput_type::class)),
        ];
    }

    /**
     * Gets the tag property value. The Tag's name, trimmed: a name blank once trimmed is refused
     * @return string|null
    */
    public function getTag(): ?string {
        $val = $this->getBackingStore()->get('tag');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tag'");
    }

    /**
     * Gets the type property value. The type property
     * @return RemoveTagActionInput_type|null
    */
    public function getType(): ?RemoveTagActionInput_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof RemoveTagActionInput_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('tag', $this->getTag());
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
     * Sets the tag property value. The Tag's name, trimmed: a name blank once trimmed is refused
     * @param string|null $value Value to set for the tag property.
    */
    public function setTag(?string $value): void {
        $this->getBackingStore()->set('tag', $value);
    }

    /**
     * Sets the type property value. The type property
     * @param RemoveTagActionInput_type|null $value Value to set for the type property.
    */
    public function setType(?RemoveTagActionInput_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

}

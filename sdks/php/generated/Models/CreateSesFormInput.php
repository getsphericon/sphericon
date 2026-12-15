<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes CreateSesEventPublishingFormInput, SesSnsFormInput
*/
class CreateSesFormInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateSesFormInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateSesFormInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateSesFormInput {
        $result = new CreateSesFormInput();
        $mappingValueNode = $parseNode->getChildNode("form");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('eventPublishing' === $mappingValue) {
                $result->setCreateSesEventPublishingFormInput(new CreateSesEventPublishingFormInput());
            } else if ('sns' === $mappingValue) {
                $result->setSesSnsFormInput(new SesSnsFormInput());
            }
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
     * Gets the CreateSesEventPublishingFormInput property value. Composed type representation for type CreateSesEventPublishingFormInput
     * @return CreateSesEventPublishingFormInput|null
    */
    public function getCreateSesEventPublishingFormInput(): ?CreateSesEventPublishingFormInput {
        $val = $this->getBackingStore()->get('createSesEventPublishingFormInput');
        if (is_null($val) || $val instanceof CreateSesEventPublishingFormInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createSesEventPublishingFormInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getCreateSesEventPublishingFormInput() !== null) {
            return $this->getCreateSesEventPublishingFormInput()->getFieldDeserializers();
        } else if ($this->getSesSnsFormInput() !== null) {
            return $this->getSesSnsFormInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the SesSnsFormInput property value. Composed type representation for type SesSnsFormInput
     * @return SesSnsFormInput|null
    */
    public function getSesSnsFormInput(): ?SesSnsFormInput {
        $val = $this->getBackingStore()->get('sesSnsFormInput');
        if (is_null($val) || $val instanceof SesSnsFormInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sesSnsFormInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getCreateSesEventPublishingFormInput() !== null) {
            $writer->writeObjectValue(null, $this->getCreateSesEventPublishingFormInput());
        } else if ($this->getSesSnsFormInput() !== null) {
            $writer->writeObjectValue(null, $this->getSesSnsFormInput());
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
     * Sets the CreateSesEventPublishingFormInput property value. Composed type representation for type CreateSesEventPublishingFormInput
     * @param CreateSesEventPublishingFormInput|null $value Value to set for the CreateSesEventPublishingFormInput property.
    */
    public function setCreateSesEventPublishingFormInput(?CreateSesEventPublishingFormInput $value): void {
        $this->getBackingStore()->set('createSesEventPublishingFormInput', $value);
    }

    /**
     * Sets the SesSnsFormInput property value. Composed type representation for type SesSnsFormInput
     * @param SesSnsFormInput|null $value Value to set for the SesSnsFormInput property.
    */
    public function setSesSnsFormInput(?SesSnsFormInput $value): void {
        $this->getBackingStore()->set('sesSnsFormInput', $value);
    }

}

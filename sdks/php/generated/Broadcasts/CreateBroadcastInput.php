<?php

namespace Sphericon\Generated\Broadcasts;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Sphericon\Generated\Models\CreateEmailBroadcastInput;
use Sphericon\Generated\Models\CreateSmsBroadcastInput;
use Sphericon\Generated\Models\CreateTelegramBroadcastInput;

/**
 * Composed type wrapper for classes CreateEmailBroadcastInput, CreateSmsBroadcastInput, CreateTelegramBroadcastInput
*/
class CreateBroadcastInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateBroadcastInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateBroadcastInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateBroadcastInput {
        $result = new CreateBroadcastInput();
        $mappingValueNode = $parseNode->getChildNode("channel");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('email' === $mappingValue) {
                $result->setCreateEmailBroadcastInput(new CreateEmailBroadcastInput());
            } else if ('sms' === $mappingValue) {
                $result->setCreateSmsBroadcastInput(new CreateSmsBroadcastInput());
            } else if ('telegram' === $mappingValue) {
                $result->setCreateTelegramBroadcastInput(new CreateTelegramBroadcastInput());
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
     * Gets the CreateEmailBroadcastInput property value. Composed type representation for type CreateEmailBroadcastInput
     * @return CreateEmailBroadcastInput|null
    */
    public function getCreateEmailBroadcastInput(): ?CreateEmailBroadcastInput {
        $val = $this->getBackingStore()->get('createEmailBroadcastInput');
        if (is_null($val) || $val instanceof CreateEmailBroadcastInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createEmailBroadcastInput'");
    }

    /**
     * Gets the CreateSmsBroadcastInput property value. Composed type representation for type CreateSmsBroadcastInput
     * @return CreateSmsBroadcastInput|null
    */
    public function getCreateSmsBroadcastInput(): ?CreateSmsBroadcastInput {
        $val = $this->getBackingStore()->get('createSmsBroadcastInput');
        if (is_null($val) || $val instanceof CreateSmsBroadcastInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createSmsBroadcastInput'");
    }

    /**
     * Gets the CreateTelegramBroadcastInput property value. Composed type representation for type CreateTelegramBroadcastInput
     * @return CreateTelegramBroadcastInput|null
    */
    public function getCreateTelegramBroadcastInput(): ?CreateTelegramBroadcastInput {
        $val = $this->getBackingStore()->get('createTelegramBroadcastInput');
        if (is_null($val) || $val instanceof CreateTelegramBroadcastInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createTelegramBroadcastInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getCreateEmailBroadcastInput() !== null) {
            return $this->getCreateEmailBroadcastInput()->getFieldDeserializers();
        } else if ($this->getCreateSmsBroadcastInput() !== null) {
            return $this->getCreateSmsBroadcastInput()->getFieldDeserializers();
        } else if ($this->getCreateTelegramBroadcastInput() !== null) {
            return $this->getCreateTelegramBroadcastInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getCreateEmailBroadcastInput() !== null) {
            $writer->writeObjectValue(null, $this->getCreateEmailBroadcastInput());
        } else if ($this->getCreateSmsBroadcastInput() !== null) {
            $writer->writeObjectValue(null, $this->getCreateSmsBroadcastInput());
        } else if ($this->getCreateTelegramBroadcastInput() !== null) {
            $writer->writeObjectValue(null, $this->getCreateTelegramBroadcastInput());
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
     * Sets the CreateEmailBroadcastInput property value. Composed type representation for type CreateEmailBroadcastInput
     * @param CreateEmailBroadcastInput|null $value Value to set for the CreateEmailBroadcastInput property.
    */
    public function setCreateEmailBroadcastInput(?CreateEmailBroadcastInput $value): void {
        $this->getBackingStore()->set('createEmailBroadcastInput', $value);
    }

    /**
     * Sets the CreateSmsBroadcastInput property value. Composed type representation for type CreateSmsBroadcastInput
     * @param CreateSmsBroadcastInput|null $value Value to set for the CreateSmsBroadcastInput property.
    */
    public function setCreateSmsBroadcastInput(?CreateSmsBroadcastInput $value): void {
        $this->getBackingStore()->set('createSmsBroadcastInput', $value);
    }

    /**
     * Sets the CreateTelegramBroadcastInput property value. Composed type representation for type CreateTelegramBroadcastInput
     * @param CreateTelegramBroadcastInput|null $value Value to set for the CreateTelegramBroadcastInput property.
    */
    public function setCreateTelegramBroadcastInput(?CreateTelegramBroadcastInput $value): void {
        $this->getBackingStore()->set('createTelegramBroadcastInput', $value);
    }

}

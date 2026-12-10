<?php

namespace Sphericon\Generated\Broadcasts\Item;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Sphericon\Generated\Models\UpdateEmailBroadcastInput;
use Sphericon\Generated\Models\UpdateSmsBroadcastInput;
use Sphericon\Generated\Models\UpdateTelegramBroadcastInput;

/**
 * Composed type wrapper for classes UpdateEmailBroadcastInput, UpdateSmsBroadcastInput, UpdateTelegramBroadcastInput
*/
class UpdateBroadcastInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new UpdateBroadcastInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return UpdateBroadcastInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): UpdateBroadcastInput {
        $result = new UpdateBroadcastInput();
        $mappingValueNode = $parseNode->getChildNode("channel");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('email' === $mappingValue) {
                $result->setUpdateEmailBroadcastInput(new UpdateEmailBroadcastInput());
            } else if ('sms' === $mappingValue) {
                $result->setUpdateSmsBroadcastInput(new UpdateSmsBroadcastInput());
            } else if ('telegram' === $mappingValue) {
                $result->setUpdateTelegramBroadcastInput(new UpdateTelegramBroadcastInput());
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getUpdateEmailBroadcastInput() !== null) {
            return $this->getUpdateEmailBroadcastInput()->getFieldDeserializers();
        } else if ($this->getUpdateSmsBroadcastInput() !== null) {
            return $this->getUpdateSmsBroadcastInput()->getFieldDeserializers();
        } else if ($this->getUpdateTelegramBroadcastInput() !== null) {
            return $this->getUpdateTelegramBroadcastInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the UpdateEmailBroadcastInput property value. Composed type representation for type UpdateEmailBroadcastInput
     * @return UpdateEmailBroadcastInput|null
    */
    public function getUpdateEmailBroadcastInput(): ?UpdateEmailBroadcastInput {
        $val = $this->getBackingStore()->get('updateEmailBroadcastInput');
        if (is_null($val) || $val instanceof UpdateEmailBroadcastInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updateEmailBroadcastInput'");
    }

    /**
     * Gets the UpdateSmsBroadcastInput property value. Composed type representation for type UpdateSmsBroadcastInput
     * @return UpdateSmsBroadcastInput|null
    */
    public function getUpdateSmsBroadcastInput(): ?UpdateSmsBroadcastInput {
        $val = $this->getBackingStore()->get('updateSmsBroadcastInput');
        if (is_null($val) || $val instanceof UpdateSmsBroadcastInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updateSmsBroadcastInput'");
    }

    /**
     * Gets the UpdateTelegramBroadcastInput property value. Composed type representation for type UpdateTelegramBroadcastInput
     * @return UpdateTelegramBroadcastInput|null
    */
    public function getUpdateTelegramBroadcastInput(): ?UpdateTelegramBroadcastInput {
        $val = $this->getBackingStore()->get('updateTelegramBroadcastInput');
        if (is_null($val) || $val instanceof UpdateTelegramBroadcastInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'updateTelegramBroadcastInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getUpdateEmailBroadcastInput() !== null) {
            $writer->writeObjectValue(null, $this->getUpdateEmailBroadcastInput());
        } else if ($this->getUpdateSmsBroadcastInput() !== null) {
            $writer->writeObjectValue(null, $this->getUpdateSmsBroadcastInput());
        } else if ($this->getUpdateTelegramBroadcastInput() !== null) {
            $writer->writeObjectValue(null, $this->getUpdateTelegramBroadcastInput());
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
     * Sets the UpdateEmailBroadcastInput property value. Composed type representation for type UpdateEmailBroadcastInput
     * @param UpdateEmailBroadcastInput|null $value Value to set for the UpdateEmailBroadcastInput property.
    */
    public function setUpdateEmailBroadcastInput(?UpdateEmailBroadcastInput $value): void {
        $this->getBackingStore()->set('updateEmailBroadcastInput', $value);
    }

    /**
     * Sets the UpdateSmsBroadcastInput property value. Composed type representation for type UpdateSmsBroadcastInput
     * @param UpdateSmsBroadcastInput|null $value Value to set for the UpdateSmsBroadcastInput property.
    */
    public function setUpdateSmsBroadcastInput(?UpdateSmsBroadcastInput $value): void {
        $this->getBackingStore()->set('updateSmsBroadcastInput', $value);
    }

    /**
     * Sets the UpdateTelegramBroadcastInput property value. Composed type representation for type UpdateTelegramBroadcastInput
     * @param UpdateTelegramBroadcastInput|null $value Value to set for the UpdateTelegramBroadcastInput property.
    */
    public function setUpdateTelegramBroadcastInput(?UpdateTelegramBroadcastInput $value): void {
        $this->getBackingStore()->set('updateTelegramBroadcastInput', $value);
    }

}

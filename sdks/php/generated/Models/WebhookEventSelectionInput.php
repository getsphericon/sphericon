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
 * Composed type wrapper for classes CustomerWebhookSelectionInput, InstanceActivityWebhookSelectionInput, OperationalWebhookSelectionInput, SystemWebhookSelectionInput
*/
class WebhookEventSelectionInput implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WebhookEventSelectionInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WebhookEventSelectionInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WebhookEventSelectionInput {
        $result = new WebhookEventSelectionInput();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('customer' === $mappingValue) {
                $result->setCustomerWebhookSelectionInput(new CustomerWebhookSelectionInput());
            } else if ('instanceActivity' === $mappingValue) {
                $result->setInstanceActivityWebhookSelectionInput(new InstanceActivityWebhookSelectionInput());
            } else if ('operational' === $mappingValue) {
                $result->setOperationalWebhookSelectionInput(new OperationalWebhookSelectionInput());
            } else if ('system' === $mappingValue) {
                $result->setSystemWebhookSelectionInput(new SystemWebhookSelectionInput());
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
     * Gets the CustomerWebhookSelectionInput property value. Composed type representation for type CustomerWebhookSelectionInput
     * @return CustomerWebhookSelectionInput|null
    */
    public function getCustomerWebhookSelectionInput(): ?CustomerWebhookSelectionInput {
        $val = $this->getBackingStore()->get('customerWebhookSelectionInput');
        if (is_null($val) || $val instanceof CustomerWebhookSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customerWebhookSelectionInput'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getCustomerWebhookSelectionInput() !== null) {
            return $this->getCustomerWebhookSelectionInput()->getFieldDeserializers();
        } else if ($this->getInstanceActivityWebhookSelectionInput() !== null) {
            return $this->getInstanceActivityWebhookSelectionInput()->getFieldDeserializers();
        } else if ($this->getOperationalWebhookSelectionInput() !== null) {
            return $this->getOperationalWebhookSelectionInput()->getFieldDeserializers();
        } else if ($this->getSystemWebhookSelectionInput() !== null) {
            return $this->getSystemWebhookSelectionInput()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the InstanceActivityWebhookSelectionInput property value. Composed type representation for type InstanceActivityWebhookSelectionInput
     * @return InstanceActivityWebhookSelectionInput|null
    */
    public function getInstanceActivityWebhookSelectionInput(): ?InstanceActivityWebhookSelectionInput {
        $val = $this->getBackingStore()->get('instanceActivityWebhookSelectionInput');
        if (is_null($val) || $val instanceof InstanceActivityWebhookSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'instanceActivityWebhookSelectionInput'");
    }

    /**
     * Gets the OperationalWebhookSelectionInput property value. Composed type representation for type OperationalWebhookSelectionInput
     * @return OperationalWebhookSelectionInput|null
    */
    public function getOperationalWebhookSelectionInput(): ?OperationalWebhookSelectionInput {
        $val = $this->getBackingStore()->get('operationalWebhookSelectionInput');
        if (is_null($val) || $val instanceof OperationalWebhookSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'operationalWebhookSelectionInput'");
    }

    /**
     * Gets the SystemWebhookSelectionInput property value. Composed type representation for type SystemWebhookSelectionInput
     * @return SystemWebhookSelectionInput|null
    */
    public function getSystemWebhookSelectionInput(): ?SystemWebhookSelectionInput {
        $val = $this->getBackingStore()->get('systemWebhookSelectionInput');
        if (is_null($val) || $val instanceof SystemWebhookSelectionInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'systemWebhookSelectionInput'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getCustomerWebhookSelectionInput() !== null) {
            $writer->writeObjectValue(null, $this->getCustomerWebhookSelectionInput());
        } else if ($this->getInstanceActivityWebhookSelectionInput() !== null) {
            $writer->writeObjectValue(null, $this->getInstanceActivityWebhookSelectionInput());
        } else if ($this->getOperationalWebhookSelectionInput() !== null) {
            $writer->writeObjectValue(null, $this->getOperationalWebhookSelectionInput());
        } else if ($this->getSystemWebhookSelectionInput() !== null) {
            $writer->writeObjectValue(null, $this->getSystemWebhookSelectionInput());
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
     * Sets the CustomerWebhookSelectionInput property value. Composed type representation for type CustomerWebhookSelectionInput
     * @param CustomerWebhookSelectionInput|null $value Value to set for the CustomerWebhookSelectionInput property.
    */
    public function setCustomerWebhookSelectionInput(?CustomerWebhookSelectionInput $value): void {
        $this->getBackingStore()->set('customerWebhookSelectionInput', $value);
    }

    /**
     * Sets the InstanceActivityWebhookSelectionInput property value. Composed type representation for type InstanceActivityWebhookSelectionInput
     * @param InstanceActivityWebhookSelectionInput|null $value Value to set for the InstanceActivityWebhookSelectionInput property.
    */
    public function setInstanceActivityWebhookSelectionInput(?InstanceActivityWebhookSelectionInput $value): void {
        $this->getBackingStore()->set('instanceActivityWebhookSelectionInput', $value);
    }

    /**
     * Sets the OperationalWebhookSelectionInput property value. Composed type representation for type OperationalWebhookSelectionInput
     * @param OperationalWebhookSelectionInput|null $value Value to set for the OperationalWebhookSelectionInput property.
    */
    public function setOperationalWebhookSelectionInput(?OperationalWebhookSelectionInput $value): void {
        $this->getBackingStore()->set('operationalWebhookSelectionInput', $value);
    }

    /**
     * Sets the SystemWebhookSelectionInput property value. Composed type representation for type SystemWebhookSelectionInput
     * @param SystemWebhookSelectionInput|null $value Value to set for the SystemWebhookSelectionInput property.
    */
    public function setSystemWebhookSelectionInput(?SystemWebhookSelectionInput $value): void {
        $this->getBackingStore()->set('systemWebhookSelectionInput', $value);
    }

}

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
 * Composed type wrapper for classes CustomerEventSelection, InstanceActivityWebhookSelection, OperationalWebhookSelection, SystemEventSelection
*/
class WebhookEventSelection implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WebhookEventSelection and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WebhookEventSelection
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WebhookEventSelection {
        $result = new WebhookEventSelection();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('customer' === $mappingValue) {
                $result->setCustomerEventSelection(new CustomerEventSelection());
            } else if ('instanceActivity' === $mappingValue) {
                $result->setInstanceActivityWebhookSelection(new InstanceActivityWebhookSelection());
            } else if ('operational' === $mappingValue) {
                $result->setOperationalWebhookSelection(new OperationalWebhookSelection());
            } else if ('system' === $mappingValue) {
                $result->setSystemEventSelection(new SystemEventSelection());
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
     * Gets the CustomerEventSelection property value. Composed type representation for type CustomerEventSelection
     * @return CustomerEventSelection|null
    */
    public function getCustomerEventSelection(): ?CustomerEventSelection {
        $val = $this->getBackingStore()->get('customerEventSelection');
        if (is_null($val) || $val instanceof CustomerEventSelection) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'customerEventSelection'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getCustomerEventSelection() !== null) {
            return $this->getCustomerEventSelection()->getFieldDeserializers();
        } else if ($this->getInstanceActivityWebhookSelection() !== null) {
            return $this->getInstanceActivityWebhookSelection()->getFieldDeserializers();
        } else if ($this->getOperationalWebhookSelection() !== null) {
            return $this->getOperationalWebhookSelection()->getFieldDeserializers();
        } else if ($this->getSystemEventSelection() !== null) {
            return $this->getSystemEventSelection()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the InstanceActivityWebhookSelection property value. Composed type representation for type InstanceActivityWebhookSelection
     * @return InstanceActivityWebhookSelection|null
    */
    public function getInstanceActivityWebhookSelection(): ?InstanceActivityWebhookSelection {
        $val = $this->getBackingStore()->get('instanceActivityWebhookSelection');
        if (is_null($val) || $val instanceof InstanceActivityWebhookSelection) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'instanceActivityWebhookSelection'");
    }

    /**
     * Gets the OperationalWebhookSelection property value. Composed type representation for type OperationalWebhookSelection
     * @return OperationalWebhookSelection|null
    */
    public function getOperationalWebhookSelection(): ?OperationalWebhookSelection {
        $val = $this->getBackingStore()->get('operationalWebhookSelection');
        if (is_null($val) || $val instanceof OperationalWebhookSelection) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'operationalWebhookSelection'");
    }

    /**
     * Gets the SystemEventSelection property value. Composed type representation for type SystemEventSelection
     * @return SystemEventSelection|null
    */
    public function getSystemEventSelection(): ?SystemEventSelection {
        $val = $this->getBackingStore()->get('systemEventSelection');
        if (is_null($val) || $val instanceof SystemEventSelection) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'systemEventSelection'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getCustomerEventSelection() !== null) {
            $writer->writeObjectValue(null, $this->getCustomerEventSelection());
        } else if ($this->getInstanceActivityWebhookSelection() !== null) {
            $writer->writeObjectValue(null, $this->getInstanceActivityWebhookSelection());
        } else if ($this->getOperationalWebhookSelection() !== null) {
            $writer->writeObjectValue(null, $this->getOperationalWebhookSelection());
        } else if ($this->getSystemEventSelection() !== null) {
            $writer->writeObjectValue(null, $this->getSystemEventSelection());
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
     * Sets the CustomerEventSelection property value. Composed type representation for type CustomerEventSelection
     * @param CustomerEventSelection|null $value Value to set for the CustomerEventSelection property.
    */
    public function setCustomerEventSelection(?CustomerEventSelection $value): void {
        $this->getBackingStore()->set('customerEventSelection', $value);
    }

    /**
     * Sets the InstanceActivityWebhookSelection property value. Composed type representation for type InstanceActivityWebhookSelection
     * @param InstanceActivityWebhookSelection|null $value Value to set for the InstanceActivityWebhookSelection property.
    */
    public function setInstanceActivityWebhookSelection(?InstanceActivityWebhookSelection $value): void {
        $this->getBackingStore()->set('instanceActivityWebhookSelection', $value);
    }

    /**
     * Sets the OperationalWebhookSelection property value. Composed type representation for type OperationalWebhookSelection
     * @param OperationalWebhookSelection|null $value Value to set for the OperationalWebhookSelection property.
    */
    public function setOperationalWebhookSelection(?OperationalWebhookSelection $value): void {
        $this->getBackingStore()->set('operationalWebhookSelection', $value);
    }

    /**
     * Sets the SystemEventSelection property value. Composed type representation for type SystemEventSelection
     * @param SystemEventSelection|null $value Value to set for the SystemEventSelection property.
    */
    public function setSystemEventSelection(?SystemEventSelection $value): void {
        $this->getBackingStore()->set('systemEventSelection', $value);
    }

}

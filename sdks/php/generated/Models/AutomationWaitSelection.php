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
 * Composed type wrapper for classes AutomationWaitSystemSelection, CustomerEventSelection, InstanceActivityEventSelection
*/
class AutomationWaitSelection implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationWaitSelection and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationWaitSelection
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationWaitSelection {
        $result = new AutomationWaitSelection();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('system' === $mappingValue) {
                $result->setAutomationWaitSystemSelection(new AutomationWaitSystemSelection());
            } else if ('customer' === $mappingValue) {
                $result->setCustomerEventSelection(new CustomerEventSelection());
            } else if ('instanceActivity' === $mappingValue) {
                $result->setInstanceActivityEventSelection(new InstanceActivityEventSelection());
            }
        }
        return $result;
    }

    /**
     * Gets the AutomationWaitSystemSelection property value. Composed type representation for type AutomationWaitSystemSelection
     * @return AutomationWaitSystemSelection|null
    */
    public function getAutomationWaitSystemSelection(): ?AutomationWaitSystemSelection {
        $val = $this->getBackingStore()->get('automationWaitSystemSelection');
        if (is_null($val) || $val instanceof AutomationWaitSystemSelection) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationWaitSystemSelection'");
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
        if ($this->getAutomationWaitSystemSelection() !== null) {
            return $this->getAutomationWaitSystemSelection()->getFieldDeserializers();
        } else if ($this->getCustomerEventSelection() !== null) {
            return $this->getCustomerEventSelection()->getFieldDeserializers();
        } else if ($this->getInstanceActivityEventSelection() !== null) {
            return $this->getInstanceActivityEventSelection()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Gets the InstanceActivityEventSelection property value. Composed type representation for type InstanceActivityEventSelection
     * @return InstanceActivityEventSelection|null
    */
    public function getInstanceActivityEventSelection(): ?InstanceActivityEventSelection {
        $val = $this->getBackingStore()->get('instanceActivityEventSelection');
        if (is_null($val) || $val instanceof InstanceActivityEventSelection) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'instanceActivityEventSelection'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getAutomationWaitSystemSelection() !== null) {
            $writer->writeObjectValue(null, $this->getAutomationWaitSystemSelection());
        } else if ($this->getCustomerEventSelection() !== null) {
            $writer->writeObjectValue(null, $this->getCustomerEventSelection());
        } else if ($this->getInstanceActivityEventSelection() !== null) {
            $writer->writeObjectValue(null, $this->getInstanceActivityEventSelection());
        }
    }

    /**
     * Sets the AutomationWaitSystemSelection property value. Composed type representation for type AutomationWaitSystemSelection
     * @param AutomationWaitSystemSelection|null $value Value to set for the AutomationWaitSystemSelection property.
    */
    public function setAutomationWaitSystemSelection(?AutomationWaitSystemSelection $value): void {
        $this->getBackingStore()->set('automationWaitSystemSelection', $value);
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
     * Sets the InstanceActivityEventSelection property value. Composed type representation for type InstanceActivityEventSelection
     * @param InstanceActivityEventSelection|null $value Value to set for the InstanceActivityEventSelection property.
    */
    public function setInstanceActivityEventSelection(?InstanceActivityEventSelection $value): void {
        $this->getBackingStore()->set('instanceActivityEventSelection', $value);
    }

}

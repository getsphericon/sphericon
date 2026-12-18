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
 * Composed type wrapper for classes AutomationStartSystemSelection, CustomerEventSelection, InstanceActivityEventSelection
*/
class AutomationStartSelection implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationStartSelection and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationStartSelection
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationStartSelection {
        $result = new AutomationStartSelection();
        $mappingValueNode = $parseNode->getChildNode("kind");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('system' === $mappingValue) {
                $result->setAutomationStartSystemSelection(new AutomationStartSystemSelection());
            } else if ('customer' === $mappingValue) {
                $result->setCustomerEventSelection(new CustomerEventSelection());
            } else if ('instanceActivity' === $mappingValue) {
                $result->setInstanceActivityEventSelection(new InstanceActivityEventSelection());
            }
        }
        return $result;
    }

    /**
     * Gets the AutomationStartSystemSelection property value. Composed type representation for type AutomationStartSystemSelection
     * @return AutomationStartSystemSelection|null
    */
    public function getAutomationStartSystemSelection(): ?AutomationStartSystemSelection {
        $val = $this->getBackingStore()->get('automationStartSystemSelection');
        if (is_null($val) || $val instanceof AutomationStartSystemSelection) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationStartSystemSelection'");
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
        if ($this->getAutomationStartSystemSelection() !== null) {
            return $this->getAutomationStartSystemSelection()->getFieldDeserializers();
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
        if ($this->getAutomationStartSystemSelection() !== null) {
            $writer->writeObjectValue(null, $this->getAutomationStartSystemSelection());
        } else if ($this->getCustomerEventSelection() !== null) {
            $writer->writeObjectValue(null, $this->getCustomerEventSelection());
        } else if ($this->getInstanceActivityEventSelection() !== null) {
            $writer->writeObjectValue(null, $this->getInstanceActivityEventSelection());
        }
    }

    /**
     * Sets the AutomationStartSystemSelection property value. Composed type representation for type AutomationStartSystemSelection
     * @param AutomationStartSystemSelection|null $value Value to set for the AutomationStartSystemSelection property.
    */
    public function setAutomationStartSystemSelection(?AutomationStartSystemSelection $value): void {
        $this->getBackingStore()->set('automationStartSystemSelection', $value);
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

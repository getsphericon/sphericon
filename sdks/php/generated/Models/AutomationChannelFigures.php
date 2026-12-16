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
 * Composed type wrapper for classes AutomationEmailFigures, AutomationSmsFigures, AutomationTelegramFigures
*/
class AutomationChannelFigures implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationChannelFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationChannelFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationChannelFigures {
        $result = new AutomationChannelFigures();
        $mappingValueNode = $parseNode->getChildNode("channel");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('email' === $mappingValue) {
                $result->setAutomationEmailFigures(new AutomationEmailFigures());
            } else if ('sms' === $mappingValue) {
                $result->setAutomationSmsFigures(new AutomationSmsFigures());
            } else if ('telegram' === $mappingValue) {
                $result->setAutomationTelegramFigures(new AutomationTelegramFigures());
            }
        }
        return $result;
    }

    /**
     * Gets the AutomationEmailFigures property value. Composed type representation for type AutomationEmailFigures
     * @return AutomationEmailFigures|null
    */
    public function getAutomationEmailFigures(): ?AutomationEmailFigures {
        $val = $this->getBackingStore()->get('automationEmailFigures');
        if (is_null($val) || $val instanceof AutomationEmailFigures) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationEmailFigures'");
    }

    /**
     * Gets the AutomationSmsFigures property value. Composed type representation for type AutomationSmsFigures
     * @return AutomationSmsFigures|null
    */
    public function getAutomationSmsFigures(): ?AutomationSmsFigures {
        $val = $this->getBackingStore()->get('automationSmsFigures');
        if (is_null($val) || $val instanceof AutomationSmsFigures) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationSmsFigures'");
    }

    /**
     * Gets the AutomationTelegramFigures property value. Composed type representation for type AutomationTelegramFigures
     * @return AutomationTelegramFigures|null
    */
    public function getAutomationTelegramFigures(): ?AutomationTelegramFigures {
        $val = $this->getBackingStore()->get('automationTelegramFigures');
        if (is_null($val) || $val instanceof AutomationTelegramFigures) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationTelegramFigures'");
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
        if ($this->getAutomationEmailFigures() !== null) {
            return $this->getAutomationEmailFigures()->getFieldDeserializers();
        } else if ($this->getAutomationSmsFigures() !== null) {
            return $this->getAutomationSmsFigures()->getFieldDeserializers();
        } else if ($this->getAutomationTelegramFigures() !== null) {
            return $this->getAutomationTelegramFigures()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getAutomationEmailFigures() !== null) {
            $writer->writeObjectValue(null, $this->getAutomationEmailFigures());
        } else if ($this->getAutomationSmsFigures() !== null) {
            $writer->writeObjectValue(null, $this->getAutomationSmsFigures());
        } else if ($this->getAutomationTelegramFigures() !== null) {
            $writer->writeObjectValue(null, $this->getAutomationTelegramFigures());
        }
    }

    /**
     * Sets the AutomationEmailFigures property value. Composed type representation for type AutomationEmailFigures
     * @param AutomationEmailFigures|null $value Value to set for the AutomationEmailFigures property.
    */
    public function setAutomationEmailFigures(?AutomationEmailFigures $value): void {
        $this->getBackingStore()->set('automationEmailFigures', $value);
    }

    /**
     * Sets the AutomationSmsFigures property value. Composed type representation for type AutomationSmsFigures
     * @param AutomationSmsFigures|null $value Value to set for the AutomationSmsFigures property.
    */
    public function setAutomationSmsFigures(?AutomationSmsFigures $value): void {
        $this->getBackingStore()->set('automationSmsFigures', $value);
    }

    /**
     * Sets the AutomationTelegramFigures property value. Composed type representation for type AutomationTelegramFigures
     * @param AutomationTelegramFigures|null $value Value to set for the AutomationTelegramFigures property.
    */
    public function setAutomationTelegramFigures(?AutomationTelegramFigures $value): void {
        $this->getBackingStore()->set('automationTelegramFigures', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

}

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
 * Composed type wrapper for classes AttentionAutomationObject, AttentionBroadcastObject, AttentionIntegrationObject, AttentionSendingDomainEnvelopeObject, AttentionSendingDomainObject, AttentionWebhookEndpointObject
*/
class AttentionObject implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AttentionObject and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AttentionObject
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AttentionObject {
        $result = new AttentionObject();
        $mappingValueNode = $parseNode->getChildNode("type");
        if ($mappingValueNode !== null) {
            $mappingValue = $mappingValueNode->getStringValue();
            if ('automation' === $mappingValue) {
                $result->setAttentionAutomationObject(new AttentionAutomationObject());
            } else if ('broadcast' === $mappingValue) {
                $result->setAttentionBroadcastObject(new AttentionBroadcastObject());
            } else if ('integration' === $mappingValue) {
                $result->setAttentionIntegrationObject(new AttentionIntegrationObject());
            } else if ('sendingDomainEnvelope' === $mappingValue) {
                $result->setAttentionSendingDomainEnvelopeObject(new AttentionSendingDomainEnvelopeObject());
            } else if ('sendingDomain' === $mappingValue) {
                $result->setAttentionSendingDomainObject(new AttentionSendingDomainObject());
            } else if ('webhookEndpoint' === $mappingValue) {
                $result->setAttentionWebhookEndpointObject(new AttentionWebhookEndpointObject());
            }
        }
        return $result;
    }

    /**
     * Gets the AttentionAutomationObject property value. Composed type representation for type AttentionAutomationObject
     * @return AttentionAutomationObject|null
    */
    public function getAttentionAutomationObject(): ?AttentionAutomationObject {
        $val = $this->getBackingStore()->get('attentionAutomationObject');
        if (is_null($val) || $val instanceof AttentionAutomationObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attentionAutomationObject'");
    }

    /**
     * Gets the AttentionBroadcastObject property value. Composed type representation for type AttentionBroadcastObject
     * @return AttentionBroadcastObject|null
    */
    public function getAttentionBroadcastObject(): ?AttentionBroadcastObject {
        $val = $this->getBackingStore()->get('attentionBroadcastObject');
        if (is_null($val) || $val instanceof AttentionBroadcastObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attentionBroadcastObject'");
    }

    /**
     * Gets the AttentionIntegrationObject property value. Composed type representation for type AttentionIntegrationObject
     * @return AttentionIntegrationObject|null
    */
    public function getAttentionIntegrationObject(): ?AttentionIntegrationObject {
        $val = $this->getBackingStore()->get('attentionIntegrationObject');
        if (is_null($val) || $val instanceof AttentionIntegrationObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attentionIntegrationObject'");
    }

    /**
     * Gets the AttentionSendingDomainEnvelopeObject property value. Composed type representation for type AttentionSendingDomainEnvelopeObject
     * @return AttentionSendingDomainEnvelopeObject|null
    */
    public function getAttentionSendingDomainEnvelopeObject(): ?AttentionSendingDomainEnvelopeObject {
        $val = $this->getBackingStore()->get('attentionSendingDomainEnvelopeObject');
        if (is_null($val) || $val instanceof AttentionSendingDomainEnvelopeObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attentionSendingDomainEnvelopeObject'");
    }

    /**
     * Gets the AttentionSendingDomainObject property value. Composed type representation for type AttentionSendingDomainObject
     * @return AttentionSendingDomainObject|null
    */
    public function getAttentionSendingDomainObject(): ?AttentionSendingDomainObject {
        $val = $this->getBackingStore()->get('attentionSendingDomainObject');
        if (is_null($val) || $val instanceof AttentionSendingDomainObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attentionSendingDomainObject'");
    }

    /**
     * Gets the AttentionWebhookEndpointObject property value. Composed type representation for type AttentionWebhookEndpointObject
     * @return AttentionWebhookEndpointObject|null
    */
    public function getAttentionWebhookEndpointObject(): ?AttentionWebhookEndpointObject {
        $val = $this->getBackingStore()->get('attentionWebhookEndpointObject');
        if (is_null($val) || $val instanceof AttentionWebhookEndpointObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'attentionWebhookEndpointObject'");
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
        if ($this->getAttentionAutomationObject() !== null) {
            return $this->getAttentionAutomationObject()->getFieldDeserializers();
        } else if ($this->getAttentionBroadcastObject() !== null) {
            return $this->getAttentionBroadcastObject()->getFieldDeserializers();
        } else if ($this->getAttentionIntegrationObject() !== null) {
            return $this->getAttentionIntegrationObject()->getFieldDeserializers();
        } else if ($this->getAttentionSendingDomainEnvelopeObject() !== null) {
            return $this->getAttentionSendingDomainEnvelopeObject()->getFieldDeserializers();
        } else if ($this->getAttentionSendingDomainObject() !== null) {
            return $this->getAttentionSendingDomainObject()->getFieldDeserializers();
        } else if ($this->getAttentionWebhookEndpointObject() !== null) {
            return $this->getAttentionWebhookEndpointObject()->getFieldDeserializers();
        }
        return [];
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getAttentionAutomationObject() !== null) {
            $writer->writeObjectValue(null, $this->getAttentionAutomationObject());
        } else if ($this->getAttentionBroadcastObject() !== null) {
            $writer->writeObjectValue(null, $this->getAttentionBroadcastObject());
        } else if ($this->getAttentionIntegrationObject() !== null) {
            $writer->writeObjectValue(null, $this->getAttentionIntegrationObject());
        } else if ($this->getAttentionSendingDomainEnvelopeObject() !== null) {
            $writer->writeObjectValue(null, $this->getAttentionSendingDomainEnvelopeObject());
        } else if ($this->getAttentionSendingDomainObject() !== null) {
            $writer->writeObjectValue(null, $this->getAttentionSendingDomainObject());
        } else if ($this->getAttentionWebhookEndpointObject() !== null) {
            $writer->writeObjectValue(null, $this->getAttentionWebhookEndpointObject());
        }
    }

    /**
     * Sets the AttentionAutomationObject property value. Composed type representation for type AttentionAutomationObject
     * @param AttentionAutomationObject|null $value Value to set for the AttentionAutomationObject property.
    */
    public function setAttentionAutomationObject(?AttentionAutomationObject $value): void {
        $this->getBackingStore()->set('attentionAutomationObject', $value);
    }

    /**
     * Sets the AttentionBroadcastObject property value. Composed type representation for type AttentionBroadcastObject
     * @param AttentionBroadcastObject|null $value Value to set for the AttentionBroadcastObject property.
    */
    public function setAttentionBroadcastObject(?AttentionBroadcastObject $value): void {
        $this->getBackingStore()->set('attentionBroadcastObject', $value);
    }

    /**
     * Sets the AttentionIntegrationObject property value. Composed type representation for type AttentionIntegrationObject
     * @param AttentionIntegrationObject|null $value Value to set for the AttentionIntegrationObject property.
    */
    public function setAttentionIntegrationObject(?AttentionIntegrationObject $value): void {
        $this->getBackingStore()->set('attentionIntegrationObject', $value);
    }

    /**
     * Sets the AttentionSendingDomainEnvelopeObject property value. Composed type representation for type AttentionSendingDomainEnvelopeObject
     * @param AttentionSendingDomainEnvelopeObject|null $value Value to set for the AttentionSendingDomainEnvelopeObject property.
    */
    public function setAttentionSendingDomainEnvelopeObject(?AttentionSendingDomainEnvelopeObject $value): void {
        $this->getBackingStore()->set('attentionSendingDomainEnvelopeObject', $value);
    }

    /**
     * Sets the AttentionSendingDomainObject property value. Composed type representation for type AttentionSendingDomainObject
     * @param AttentionSendingDomainObject|null $value Value to set for the AttentionSendingDomainObject property.
    */
    public function setAttentionSendingDomainObject(?AttentionSendingDomainObject $value): void {
        $this->getBackingStore()->set('attentionSendingDomainObject', $value);
    }

    /**
     * Sets the AttentionWebhookEndpointObject property value. Composed type representation for type AttentionWebhookEndpointObject
     * @param AttentionWebhookEndpointObject|null $value Value to set for the AttentionWebhookEndpointObject property.
    */
    public function setAttentionWebhookEndpointObject(?AttentionWebhookEndpointObject $value): void {
        $this->getBackingStore()->set('attentionWebhookEndpointObject', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

}

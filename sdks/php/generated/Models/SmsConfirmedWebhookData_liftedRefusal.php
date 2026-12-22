<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\ComposedTypeWrapper;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\ParseNodeHelper;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Composed type wrapper for classes bool, SmsConfirmedWebhookData_liftedRefusalMember1
*/
class SmsConfirmedWebhookData_liftedRefusal implements BackedModel, ComposedTypeWrapper, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SmsConfirmedWebhookData_liftedRefusal and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SmsConfirmedWebhookData_liftedRefusal
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SmsConfirmedWebhookData_liftedRefusal {
        $result = new SmsConfirmedWebhookData_liftedRefusal();
        if ($parseNode->getBooleanValue() !== null) {
            $result->setBoolean($parseNode->getBooleanValue());
        } else {
            $result->setSmsConfirmedWebhookDataLiftedRefusalMember1(new SmsConfirmedWebhookData_liftedRefusalMember1());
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
     * Gets the boolean property value. Composed type representation for type bool
     * @return bool|null
    */
    public function getBoolean(): ?bool {
        $val = $this->getBackingStore()->get('boolean');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'boolean'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        if ($this->getSmsConfirmedWebhookDataLiftedRefusalMember1() !== null) {
            return ParseNodeHelper::mergeDeserializersForIntersectionWrapper($this->getSmsConfirmedWebhookDataLiftedRefusalMember1());
        }
        return [];
    }

    /**
     * Gets the SmsConfirmedWebhookData_liftedRefusalMember1 property value. Composed type representation for type SmsConfirmedWebhookData_liftedRefusalMember1
     * @return SmsConfirmedWebhookData_liftedRefusalMember1|null
    */
    public function getSmsConfirmedWebhookDataLiftedRefusalMember1(): ?SmsConfirmedWebhookData_liftedRefusalMember1 {
        $val = $this->getBackingStore()->get('smsConfirmedWebhookData_liftedRefusalMember1');
        if (is_null($val) || $val instanceof SmsConfirmedWebhookData_liftedRefusalMember1) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'smsConfirmedWebhookData_liftedRefusalMember1'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        if ($this->getBoolean() !== null) {
            $writer->writeBooleanValue(null, $this->getBoolean());
        } else {
            $writer->writeObjectValue(null, $this->getSmsConfirmedWebhookDataLiftedRefusalMember1());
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
     * Sets the boolean property value. Composed type representation for type bool
     * @param bool|null $value Value to set for the boolean property.
    */
    public function setBoolean(?bool $value): void {
        $this->getBackingStore()->set('boolean', $value);
    }

    /**
     * Sets the SmsConfirmedWebhookData_liftedRefusalMember1 property value. Composed type representation for type SmsConfirmedWebhookData_liftedRefusalMember1
     * @param SmsConfirmedWebhookData_liftedRefusalMember1|null $value Value to set for the SmsConfirmedWebhookData_liftedRefusalMember1 property.
    */
    public function setSmsConfirmedWebhookDataLiftedRefusalMember1(?SmsConfirmedWebhookData_liftedRefusalMember1 $value): void {
        $this->getBackingStore()->set('smsConfirmedWebhookData_liftedRefusalMember1', $value);
    }

}

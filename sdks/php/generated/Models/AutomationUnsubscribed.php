<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * An automation's unsubscribes on each Channel it sends on
*/
class AutomationUnsubscribed implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AutomationUnsubscribed and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AutomationUnsubscribed
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AutomationUnsubscribed {
        return new AutomationUnsubscribed();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the email property value. `email.unsubscribed` Events that name the automation
     * @return int|null
    */
    public function getEmail(): ?int {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'email'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'email' => fn(ParseNode $n) => $o->setEmail($n->getIntegerValue()),
            'sms' => fn(ParseNode $n) => $o->setSms($n->getIntegerValue()),
            'telegram' => fn(ParseNode $n) => $o->setTelegram($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the sms property value. `sms.unsubscribed` Events that name the automation
     * @return int|null
    */
    public function getSms(): ?int {
        $val = $this->getBackingStore()->get('sms');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sms'");
    }

    /**
     * Gets the telegram property value. `telegram.unsubscribed` Events that name the automation
     * @return int|null
    */
    public function getTelegram(): ?int {
        $val = $this->getBackingStore()->get('telegram');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'telegram'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('email', $this->getEmail());
        $writer->writeIntegerValue('sms', $this->getSms());
        $writer->writeIntegerValue('telegram', $this->getTelegram());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the email property value. `email.unsubscribed` Events that name the automation
     * @param int|null $value Value to set for the email property.
    */
    public function setEmail(?int $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the sms property value. `sms.unsubscribed` Events that name the automation
     * @param int|null $value Value to set for the sms property.
    */
    public function setSms(?int $value): void {
        $this->getBackingStore()->set('sms', $value);
    }

    /**
     * Sets the telegram property value. `telegram.unsubscribed` Events that name the automation
     * @param int|null $value Value to set for the telegram property.
    */
    public function setTelegram(?int $value): void {
        $this->getBackingStore()->set('telegram', $value);
    }

}

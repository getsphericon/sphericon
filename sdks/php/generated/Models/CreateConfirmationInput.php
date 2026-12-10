<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Request body for recording consent collected outside sphericon
*/
class CreateConfirmationInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateConfirmationInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateConfirmationInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateConfirmationInput {
        return new CreateConfirmationInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the brand property value. The brand the person agreed to hear from
     * @return string|null
    */
    public function getBrand(): ?string {
        $val = $this->getBackingStore()->get('brand');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'brand'");
    }

    /**
     * Gets the channel property value. The Channel the consent is for: `email` or `sms`. A Telegram chat is its own opt-in and takes none
     * @return ConsentChannel|null
    */
    public function getChannel(): ?ConsentChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof ConsentChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the destination property value. What consented: an email address on `email`, a phone number with its country code on `sms` (stored in E.164)
     * @return string|null
    */
    public function getDestination(): ?string {
        $val = $this->getBackingStore()->get('destination');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destination'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'brand' => fn(ParseNode $n) => $o->setBrand($n->getStringValue()),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(ConsentChannel::class)),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getStringValue()),
            'occurredAt' => fn(ParseNode $n) => $o->setOccurredAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'source' => fn(ParseNode $n) => $o->setSource($n->getStringValue()),
            'wording' => fn(ParseNode $n) => $o->setWording($n->getStringValue()),
        ];
    }

    /**
     * Gets the occurredAt property value. When the person gave the consent; now when omitted. A time in the future is taken as now. Consent given before the destination last withdrew it changes nothing
     * @return Timestamp|null
    */
    public function getOccurredAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('occurredAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'occurredAt'");
    }

    /**
     * Gets the source property value. Where the consent was collected: a form, a page, a checkout, a verification service
     * @return string|null
    */
    public function getSource(): ?string {
        $val = $this->getBackingStore()->get('source');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'source'");
    }

    /**
     * Gets the wording property value. The consent wording the person was shown and agreed to
     * @return string|null
    */
    public function getWording(): ?string {
        $val = $this->getBackingStore()->get('wording');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'wording'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('brand', $this->getBrand());
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('destination', $this->getDestination());
        $writer->writeObjectValue('occurredAt', $this->getOccurredAt());
        $writer->writeStringValue('source', $this->getSource());
        $writer->writeStringValue('wording', $this->getWording());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the brand property value. The brand the person agreed to hear from
     * @param string|null $value Value to set for the brand property.
    */
    public function setBrand(?string $value): void {
        $this->getBackingStore()->set('brand', $value);
    }

    /**
     * Sets the channel property value. The Channel the consent is for: `email` or `sms`. A Telegram chat is its own opt-in and takes none
     * @param ConsentChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?ConsentChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the destination property value. What consented: an email address on `email`, a phone number with its country code on `sms` (stored in E.164)
     * @param string|null $value Value to set for the destination property.
    */
    public function setDestination(?string $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the occurredAt property value. When the person gave the consent; now when omitted. A time in the future is taken as now. Consent given before the destination last withdrew it changes nothing
     * @param Timestamp|null $value Value to set for the occurredAt property.
    */
    public function setOccurredAt(?Timestamp $value): void {
        $this->getBackingStore()->set('occurredAt', $value);
    }

    /**
     * Sets the source property value. Where the consent was collected: a form, a page, a checkout, a verification service
     * @param string|null $value Value to set for the source property.
    */
    public function setSource(?string $value): void {
        $this->getBackingStore()->set('source', $value);
    }

    /**
     * Sets the wording property value. The consent wording the person was shown and agreed to
     * @param string|null $value Value to set for the wording property.
    */
    public function setWording(?string $value): void {
        $this->getBackingStore()->set('wording', $value);
    }

}

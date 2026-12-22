<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The data of `contact.opt_outs_carried`
*/
class OptOutsCarriedWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new OptOutsCarriedWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return OptOutsCarriedWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): OptOutsCarriedWebhookData {
        return new OptOutsCarriedWebhookData();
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
     * Gets the channel property value. A Channel whose messages track opens and clicks, so a Destination on it can consent to being tracked (ADR 0120)
     * @return EngagementTrackingChannel|null
    */
    public function getChannel(): ?EngagementTrackingChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof EngagementTrackingChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getContactId(): ?string {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
    }

    /**
     * Gets the email property value. The Contact's new address, on email
     * @return OptOutsCarriedWebhookData_email|null
    */
    public function getEmail(): ?OptOutsCarriedWebhookData_email {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof OptOutsCarriedWebhookData_email) {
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
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(EngagementTrackingChannel::class)),
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getStringValue()),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([OptOutsCarriedWebhookData_email::class, 'createFromDiscriminatorValue'])),
            'observedAt' => fn(ParseNode $n) => $o->setObservedAt($n->getDateTimeValue()),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getObjectValue([OptOutsCarriedWebhookData_phone::class, 'createFromDiscriminatorValue'])),
            'sources' => fn(ParseNode $n) => $o->setSources($n->getCollectionOfObjectValues([CarriedSourceWebhookData::class, 'createFromDiscriminatorValue'])),
            'via' => fn(ParseNode $n) => $o->setVia($n->getStringValue()),
        ];
    }

    /**
     * Gets the observedAt property value. The observedAt property
     * @return DateTime|null
    */
    public function getObservedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('observedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'observedAt'");
    }

    /**
     * Gets the phone property value. The Contact's new number, on sms
     * @return OptOutsCarriedWebhookData_phone|null
    */
    public function getPhone(): ?OptOutsCarriedWebhookData_phone {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || $val instanceof OptOutsCarriedWebhookData_phone) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the sources property value. The Sending sources whose Unsubscribes were carried to the new destination
     * @return array<CarriedSourceWebhookData>|null
    */
    public function getSources(): ?array {
        $val = $this->getBackingStore()->get('sources');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, CarriedSourceWebhookData::class);
            /** @var array<CarriedSourceWebhookData>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sources'");
    }

    /**
     * Gets the via property value. How they came: `address_change`
     * @return string|null
    */
    public function getVia(): ?string {
        $val = $this->getBackingStore()->get('via');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'via'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('contactId', $this->getContactId());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeDateTimeValue('observedAt', $this->getObservedAt());
        $writer->writeObjectValue('phone', $this->getPhone());
        $writer->writeCollectionOfObjectValues('sources', $this->getSources());
        $writer->writeStringValue('via', $this->getVia());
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
     * Sets the channel property value. A Channel whose messages track opens and clicks, so a Destination on it can consent to being tracked (ADR 0120)
     * @param EngagementTrackingChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?EngagementTrackingChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the contactId property.
    */
    public function setContactId(?string $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the email property value. The Contact's new address, on email
     * @param OptOutsCarriedWebhookData_email|null $value Value to set for the email property.
    */
    public function setEmail(?OptOutsCarriedWebhookData_email $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the observedAt property value. The observedAt property
     * @param DateTime|null $value Value to set for the observedAt property.
    */
    public function setObservedAt(?DateTime $value): void {
        $this->getBackingStore()->set('observedAt', $value);
    }

    /**
     * Sets the phone property value. The Contact's new number, on sms
     * @param OptOutsCarriedWebhookData_phone|null $value Value to set for the phone property.
    */
    public function setPhone(?OptOutsCarriedWebhookData_phone $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the sources property value. The Sending sources whose Unsubscribes were carried to the new destination
     * @param array<CarriedSourceWebhookData>|null $value Value to set for the sources property.
    */
    public function setSources(?array $value): void {
        $this->getBackingStore()->set('sources', $value);
    }

    /**
     * Sets the via property value. How they came: `address_change`
     * @param string|null $value Value to set for the via property.
    */
    public function setVia(?string $value): void {
        $this->getBackingStore()->set('via', $value);
    }

}

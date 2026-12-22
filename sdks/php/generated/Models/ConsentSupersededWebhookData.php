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

/**
 * The data of `contact.consent_superseded`
*/
class ConsentSupersededWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConsentSupersededWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConsentSupersededWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConsentSupersededWebhookData {
        return new ConsentSupersededWebhookData();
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
     * Gets the email property value. The email property
     * @return ConsentSupersededWebhookData_email|null
    */
    public function getEmail(): ?ConsentSupersededWebhookData_email {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof ConsentSupersededWebhookData_email) {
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
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([ConsentSupersededWebhookData_email::class, 'createFromDiscriminatorValue'])),
            'integrationId' => fn(ParseNode $n) => $o->setIntegrationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'observation' => fn(ParseNode $n) => $o->setObservation($n->getEnumValue(ConsentObservation::class)),
            'observedAt' => fn(ParseNode $n) => $o->setObservedAt($n->getDateTimeValue()),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getObjectValue([ConsentSupersededWebhookData_phone::class, 'createFromDiscriminatorValue'])),
            'provenance' => fn(ParseNode $n) => $o->setProvenance($n->getObjectValue([ConsentSupersededWebhookData_provenance::class, 'createFromDiscriminatorValue'])),
            'via' => fn(ParseNode $n) => $o->setVia($n->getObjectValue([ConsentSupersededWebhookData_via::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the integrationId property value. The integrationId property
     * @return EntityId|null
    */
    public function getIntegrationId(): ?EntityId {
        $val = $this->getBackingStore()->get('integrationId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integrationId'");
    }

    /**
     * Gets the observation property value. What a superseded consent observation saw
     * @return ConsentObservation|null
    */
    public function getObservation(): ?ConsentObservation {
        $val = $this->getBackingStore()->get('observation');
        if (is_null($val) || $val instanceof ConsentObservation) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'observation'");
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
     * Gets the phone property value. The phone property
     * @return ConsentSupersededWebhookData_phone|null
    */
    public function getPhone(): ?ConsentSupersededWebhookData_phone {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || $val instanceof ConsentSupersededWebhookData_phone) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the provenance property value. Who recorded it, on a tracking observation
     * @return ConsentSupersededWebhookData_provenance|null
    */
    public function getProvenance(): ?ConsentSupersededWebhookData_provenance {
        $val = $this->getBackingStore()->get('provenance');
        if (is_null($val) || $val instanceof ConsentSupersededWebhookData_provenance) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'provenance'");
    }

    /**
     * Gets the via property value. How the person stopped, on a stop
     * @return ConsentSupersededWebhookData_via|null
    */
    public function getVia(): ?ConsentSupersededWebhookData_via {
        $val = $this->getBackingStore()->get('via');
        if (is_null($val) || $val instanceof ConsentSupersededWebhookData_via) {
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
        $writer->writeObjectValue('integrationId', $this->getIntegrationId());
        $writer->writeEnumValue('observation', $this->getObservation());
        $writer->writeDateTimeValue('observedAt', $this->getObservedAt());
        $writer->writeObjectValue('phone', $this->getPhone());
        $writer->writeObjectValue('provenance', $this->getProvenance());
        $writer->writeObjectValue('via', $this->getVia());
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
     * Sets the email property value. The email property
     * @param ConsentSupersededWebhookData_email|null $value Value to set for the email property.
    */
    public function setEmail(?ConsentSupersededWebhookData_email $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the integrationId property value. The integrationId property
     * @param EntityId|null $value Value to set for the integrationId property.
    */
    public function setIntegrationId(?EntityId $value): void {
        $this->getBackingStore()->set('integrationId', $value);
    }

    /**
     * Sets the observation property value. What a superseded consent observation saw
     * @param ConsentObservation|null $value Value to set for the observation property.
    */
    public function setObservation(?ConsentObservation $value): void {
        $this->getBackingStore()->set('observation', $value);
    }

    /**
     * Sets the observedAt property value. The observedAt property
     * @param DateTime|null $value Value to set for the observedAt property.
    */
    public function setObservedAt(?DateTime $value): void {
        $this->getBackingStore()->set('observedAt', $value);
    }

    /**
     * Sets the phone property value. The phone property
     * @param ConsentSupersededWebhookData_phone|null $value Value to set for the phone property.
    */
    public function setPhone(?ConsentSupersededWebhookData_phone $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the provenance property value. Who recorded it, on a tracking observation
     * @param ConsentSupersededWebhookData_provenance|null $value Value to set for the provenance property.
    */
    public function setProvenance(?ConsentSupersededWebhookData_provenance $value): void {
        $this->getBackingStore()->set('provenance', $value);
    }

    /**
     * Sets the via property value. How the person stopped, on a stop
     * @param ConsentSupersededWebhookData_via|null $value Value to set for the via property.
    */
    public function setVia(?ConsentSupersededWebhookData_via $value): void {
        $this->getBackingStore()->set('via', $value);
    }

}

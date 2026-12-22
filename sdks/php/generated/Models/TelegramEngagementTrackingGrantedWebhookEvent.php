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
 * One delivery to a Webhook endpoint, of the event type `Type` with its `Data`. The body is signed by the Standard Webhooks scheme (`webhook-id`, `webhook-timestamp`, `webhook-signature`); route a delivery by its `type`.
*/
class TelegramEngagementTrackingGrantedWebhookEvent implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TelegramEngagementTrackingGrantedWebhookEvent and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TelegramEngagementTrackingGrantedWebhookEvent
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TelegramEngagementTrackingGrantedWebhookEvent {
        return new TelegramEngagementTrackingGrantedWebhookEvent();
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
     * Gets the contactId property value. The Contact the event is about; null for an anonymous Event and for an event about no Contact
     * @return EntityId|null
    */
    public function getContactId(): ?EntityId {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
    }

    /**
     * Gets the data property value. What happened, shaped by `type`
     * @return EngagementTrackingWebhookData|null
    */
    public function getData(): ?EngagementTrackingWebhookData {
        $val = $this->getBackingStore()->get('data');
        if (is_null($val) || $val instanceof EngagementTrackingWebhookData) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'data'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'data' => fn(ParseNode $n) => $o->setData($n->getObjectValue([EngagementTrackingWebhookData::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'occurredAt' => fn(ParseNode $n) => $o->setOccurredAt($n->getDateTimeValue()),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getObjectValue([TelegramEngagementTrackingGrantedWebhookEvent_subject::class, 'createFromDiscriminatorValue'])),
            'type' => fn(ParseNode $n) => $o->setType($n->getEnumValue(TelegramEngagementTrackingGrantedWebhookEvent_type::class)),
            'workspaceId' => fn(ParseNode $n) => $o->setWorkspaceId($n->getStringValue()),
        ];
    }

    /**
     * Gets the id property value. The delivery's id, the same on every retry of it: a receiver drops a repeat by it. It is the `webhook-id` header too.
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the occurredAt property value. When the event happened
     * @return DateTime|null
    */
    public function getOccurredAt(): ?DateTime {
        $val = $this->getBackingStore()->get('occurredAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'occurredAt'");
    }

    /**
     * Gets the subject property value. The subject the Event names (an email address or the customer's subject id); null for an anonymous Event and for an event that is no Event (an Audit entry, a Needs attention change)
     * @return TelegramEngagementTrackingGrantedWebhookEvent_subject|null
    */
    public function getSubject(): ?TelegramEngagementTrackingGrantedWebhookEvent_subject {
        $val = $this->getBackingStore()->get('subject');
        if (is_null($val) || $val instanceof TelegramEngagementTrackingGrantedWebhookEvent_subject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subject'");
    }

    /**
     * Gets the type property value. The event type: a System event's action, an operational subscription, or a customer's own action
     * @return TelegramEngagementTrackingGrantedWebhookEvent_type|null
    */
    public function getType(): ?TelegramEngagementTrackingGrantedWebhookEvent_type {
        $val = $this->getBackingStore()->get('type');
        if (is_null($val) || $val instanceof TelegramEngagementTrackingGrantedWebhookEvent_type) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'type'");
    }

    /**
     * Gets the workspaceId property value. The Workspace the event belongs to
     * @return string|null
    */
    public function getWorkspaceId(): ?string {
        $val = $this->getBackingStore()->get('workspaceId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'workspaceId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('contactId', $this->getContactId());
        $writer->writeObjectValue('data', $this->getData());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeDateTimeValue('occurredAt', $this->getOccurredAt());
        $writer->writeObjectValue('subject', $this->getSubject());
        $writer->writeEnumValue('type', $this->getType());
        $writer->writeStringValue('workspaceId', $this->getWorkspaceId());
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
     * Sets the contactId property value. The Contact the event is about; null for an anonymous Event and for an event about no Contact
     * @param EntityId|null $value Value to set for the contactId property.
    */
    public function setContactId(?EntityId $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the data property value. What happened, shaped by `type`
     * @param EngagementTrackingWebhookData|null $value Value to set for the data property.
    */
    public function setData(?EngagementTrackingWebhookData $value): void {
        $this->getBackingStore()->set('data', $value);
    }

    /**
     * Sets the id property value. The delivery's id, the same on every retry of it: a receiver drops a repeat by it. It is the `webhook-id` header too.
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the occurredAt property value. When the event happened
     * @param DateTime|null $value Value to set for the occurredAt property.
    */
    public function setOccurredAt(?DateTime $value): void {
        $this->getBackingStore()->set('occurredAt', $value);
    }

    /**
     * Sets the subject property value. The subject the Event names (an email address or the customer's subject id); null for an anonymous Event and for an event that is no Event (an Audit entry, a Needs attention change)
     * @param TelegramEngagementTrackingGrantedWebhookEvent_subject|null $value Value to set for the subject property.
    */
    public function setSubject(?TelegramEngagementTrackingGrantedWebhookEvent_subject $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

    /**
     * Sets the type property value. The event type: a System event's action, an operational subscription, or a customer's own action
     * @param TelegramEngagementTrackingGrantedWebhookEvent_type|null $value Value to set for the type property.
    */
    public function setType(?TelegramEngagementTrackingGrantedWebhookEvent_type $value): void {
        $this->getBackingStore()->set('type', $value);
    }

    /**
     * Sets the workspaceId property value. The Workspace the event belongs to
     * @param string|null $value Value to set for the workspaceId property.
    */
    public function setWorkspaceId(?string $value): void {
        $this->getBackingStore()->set('workspaceId', $value);
    }

}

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
 * One Event of the Event log: what happened, to whom and when. What happened never changes. An anonymous Event is linked to its Contact once the person is identified, and an Erasure of the Contact deletes the Event or, for most System events, keeps it without the Contact, the addresses, the references and the personal properties. A Connection records a store's order as the order Events too: `Order Completed`, `Order Updated` for a change of the purchase, `Order Refunded` for each refund and `Order Cancelled`.
*/
class EventResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EventResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EventResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EventResource {
        return new EventResource();
    }

    /**
     * Gets the action property value. Event action: a System event (`SystemEventAction`), an Instance activity Event (`InstanceActivityAction`), or the customer's own
     * @return string|null
    */
    public function getAction(): ?string {
        $val = $this->getBackingStore()->get('action');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'action'");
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
     * Gets the automationId property value. The Automation the Event is about: an Enrollment's, or the one whose message it is about; null on every other Event, and once the Contact is erased
     * @return EntityId|null
    */
    public function getAutomationId(): ?EntityId {
        $val = $this->getBackingStore()->get('automationId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationId'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the broadcastId property value. The Broadcast whose message the Event is about; null on every other Event, and once the Contact is erased
     * @return EntityId|null
    */
    public function getBroadcastId(): ?EntityId {
        $val = $this->getBackingStore()->get('broadcastId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'broadcastId'");
    }

    /**
     * Gets the channel property value. The Channel of a System event; null on every other Event, on a System event about no Channel, and on one whose Channel an Erasure cleared
     * @return ChannelStateChannel|null
    */
    public function getChannel(): ?ChannelStateChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof ChannelStateChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the contactId property value. The Contact the Event is linked to; null for an anonymous Event, and once the Contact is erased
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
     * Gets the createdAt property value. When the Event was recorded
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the email property value. The email address the Event arrived with; null when it had none, and once the Contact is erased
     * @return EventResource_email|null
    */
    public function getEmail(): ?EventResource_email {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof EventResource_email) {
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
            'action' => fn(ParseNode $n) => $o->setAction($n->getStringValue()),
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'broadcastId' => fn(ParseNode $n) => $o->setBroadcastId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(ChannelStateChannel::class)),
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([EventResource_email::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'machine' => fn(ParseNode $n) => $o->setMachine($n->getBooleanValue()),
            'occurredAt' => fn(ParseNode $n) => $o->setOccurredAt($n->getDateTimeValue()),
            'phone' => fn(ParseNode $n) => $o->setPhone($n->getObjectValue([EventResource_phone::class, 'createFromDiscriminatorValue'])),
            'properties' => fn(ParseNode $n) => $o->setProperties($n->getObjectValue([JsonObject::class, 'createFromDiscriminatorValue'])),
            'subjectId' => fn(ParseNode $n) => $o->setSubjectId($n->getStringValue()),
        ];
    }

    /**
     * Gets the id property value. Unique identifier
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
     * Gets the machine property value. Whether the open or click was made by software, such as a link scanner, and not by the person. False on every other Event
     * @return bool|null
    */
    public function getMachine(): ?bool {
        $val = $this->getBackingStore()->get('machine');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'machine'");
    }

    /**
     * Gets the occurredAt property value. When the Event happened: the time the source gave, or when it was published if it gave none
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
     * Gets the phone property value. The phone number the Event arrived with, as it was sent; null when it had none, and once the Contact is erased
     * @return EventResource_phone|null
    */
    public function getPhone(): ?EventResource_phone {
        $val = $this->getBackingStore()->get('phone');
        if (is_null($val) || $val instanceof EventResource_phone) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'phone'");
    }

    /**
     * Gets the properties property value. The Event's properties; null when it has none. A number of more than 15 digits is rounded
     * @return JsonObject|null
    */
    public function getProperties(): ?JsonObject {
        $val = $this->getBackingStore()->get('properties');
        if (is_null($val) || $val instanceof JsonObject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'properties'");
    }

    /**
     * Gets the subjectId property value. The subject identifier the Event arrived with; empty when it had none, and once the Contact is erased
     * @return string|null
    */
    public function getSubjectId(): ?string {
        $val = $this->getBackingStore()->get('subjectId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subjectId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('action', $this->getAction());
        $writer->writeObjectValue('automationId', $this->getAutomationId());
        $writer->writeObjectValue('broadcastId', $this->getBroadcastId());
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeObjectValue('contactId', $this->getContactId());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeBooleanValue('machine', $this->getMachine());
        $writer->writeDateTimeValue('occurredAt', $this->getOccurredAt());
        $writer->writeObjectValue('phone', $this->getPhone());
        $writer->writeObjectValue('properties', $this->getProperties());
        $writer->writeStringValue('subjectId', $this->getSubjectId());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the action property value. Event action: a System event (`SystemEventAction`), an Instance activity Event (`InstanceActivityAction`), or the customer's own
     * @param string|null $value Value to set for the action property.
    */
    public function setAction(?string $value): void {
        $this->getBackingStore()->set('action', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the automationId property value. The Automation the Event is about: an Enrollment's, or the one whose message it is about; null on every other Event, and once the Contact is erased
     * @param EntityId|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?EntityId $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the broadcastId property value. The Broadcast whose message the Event is about; null on every other Event, and once the Contact is erased
     * @param EntityId|null $value Value to set for the broadcastId property.
    */
    public function setBroadcastId(?EntityId $value): void {
        $this->getBackingStore()->set('broadcastId', $value);
    }

    /**
     * Sets the channel property value. The Channel of a System event; null on every other Event, on a System event about no Channel, and on one whose Channel an Erasure cleared
     * @param ChannelStateChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?ChannelStateChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the contactId property value. The Contact the Event is linked to; null for an anonymous Event, and once the Contact is erased
     * @param EntityId|null $value Value to set for the contactId property.
    */
    public function setContactId(?EntityId $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the createdAt property value. When the Event was recorded
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the email property value. The email address the Event arrived with; null when it had none, and once the Contact is erased
     * @param EventResource_email|null $value Value to set for the email property.
    */
    public function setEmail(?EventResource_email $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the machine property value. Whether the open or click was made by software, such as a link scanner, and not by the person. False on every other Event
     * @param bool|null $value Value to set for the machine property.
    */
    public function setMachine(?bool $value): void {
        $this->getBackingStore()->set('machine', $value);
    }

    /**
     * Sets the occurredAt property value. When the Event happened: the time the source gave, or when it was published if it gave none
     * @param DateTime|null $value Value to set for the occurredAt property.
    */
    public function setOccurredAt(?DateTime $value): void {
        $this->getBackingStore()->set('occurredAt', $value);
    }

    /**
     * Sets the phone property value. The phone number the Event arrived with, as it was sent; null when it had none, and once the Contact is erased
     * @param EventResource_phone|null $value Value to set for the phone property.
    */
    public function setPhone(?EventResource_phone $value): void {
        $this->getBackingStore()->set('phone', $value);
    }

    /**
     * Sets the properties property value. The Event's properties; null when it has none. A number of more than 15 digits is rounded
     * @param JsonObject|null $value Value to set for the properties property.
    */
    public function setProperties(?JsonObject $value): void {
        $this->getBackingStore()->set('properties', $value);
    }

    /**
     * Sets the subjectId property value. The subject identifier the Event arrived with; empty when it had none, and once the Contact is erased
     * @param string|null $value Value to set for the subjectId property.
    */
    public function setSubjectId(?string $value): void {
        $this->getBackingStore()->set('subjectId', $value);
    }

}

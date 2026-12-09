<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Everything held about one contact (subject access, GDPR Art. 15/20). Thedownload is this document streamed member by member; rendered message bodiesare never part of it.
*/
class ContactExportDocument implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactExportDocument and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactExportDocument
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactExportDocument {
        return new ContactExportDocument();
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
     * Gets the broadcastRecipients property value. The contact's recipient rows in broadcasts
     * @return array<ContactExportBroadcastRecipient>|null
    */
    public function getBroadcastRecipients(): ?array {
        $val = $this->getBackingStore()->get('broadcastRecipients');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ContactExportBroadcastRecipient::class);
            /** @var array<ContactExportBroadcastRecipient>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'broadcastRecipients'");
    }

    /**
     * Gets the confirmations property value. Confirmations for the contact's addresses
     * @return array<ContactExportConfirmation>|null
    */
    public function getConfirmations(): ?array {
        $val = $this->getBackingStore()->get('confirmations');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ContactExportConfirmation::class);
            /** @var array<ContactExportConfirmation>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'confirmations'");
    }

    /**
     * Gets the contact property value. The contact
     * @return ContactExportContact|null
    */
    public function getContact(): ?ContactExportContact {
        $val = $this->getBackingStore()->get('contact');
        if (is_null($val) || $val instanceof ContactExportContact) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contact'");
    }

    /**
     * Gets the events property value. All events of the contact and its visitors
     * @return array<ContactExportEvent>|null
    */
    public function getEvents(): ?array {
        $val = $this->getBackingStore()->get('events');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ContactExportEvent::class);
            /** @var array<ContactExportEvent>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'events'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'broadcastRecipients' => fn(ParseNode $n) => $o->setBroadcastRecipients($n->getCollectionOfObjectValues([ContactExportBroadcastRecipient::class, 'createFromDiscriminatorValue'])),
            'confirmations' => fn(ParseNode $n) => $o->setConfirmations($n->getCollectionOfObjectValues([ContactExportConfirmation::class, 'createFromDiscriminatorValue'])),
            'contact' => fn(ParseNode $n) => $o->setContact($n->getObjectValue([ContactExportContact::class, 'createFromDiscriminatorValue'])),
            'events' => fn(ParseNode $n) => $o->setEvents($n->getCollectionOfObjectValues([ContactExportEvent::class, 'createFromDiscriminatorValue'])),
            'outboundMessages' => fn(ParseNode $n) => $o->setOutboundMessages($n->getCollectionOfObjectValues([ContactExportOutboundMessage::class, 'createFromDiscriminatorValue'])),
            'suppressions' => fn(ParseNode $n) => $o->setSuppressions($n->getCollectionOfObjectValues([ContactExportSuppression::class, 'createFromDiscriminatorValue'])),
            'tags' => fn(ParseNode $n) => $o->setTags($n->getCollectionOfObjectValues([ContactExportTag::class, 'createFromDiscriminatorValue'])),
            'unsubscribes' => fn(ParseNode $n) => $o->setUnsubscribes($n->getCollectionOfObjectValues([ContactExportUnsubscribe::class, 'createFromDiscriminatorValue'])),
            'visitors' => fn(ParseNode $n) => $o->setVisitors($n->getCollectionOfObjectValues([ContactExportVisitor::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the outboundMessages property value. Delivery metadata of messages sent to the contact's addresses
     * @return array<ContactExportOutboundMessage>|null
    */
    public function getOutboundMessages(): ?array {
        $val = $this->getBackingStore()->get('outboundMessages');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ContactExportOutboundMessage::class);
            /** @var array<ContactExportOutboundMessage>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'outboundMessages'");
    }

    /**
     * Gets the suppressions property value. Suppressions for the contact's addresses
     * @return array<ContactExportSuppression>|null
    */
    public function getSuppressions(): ?array {
        $val = $this->getBackingStore()->get('suppressions');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ContactExportSuppression::class);
            /** @var array<ContactExportSuppression>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'suppressions'");
    }

    /**
     * Gets the tags property value. Tags the contact carries
     * @return array<ContactExportTag>|null
    */
    public function getTags(): ?array {
        $val = $this->getBackingStore()->get('tags');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ContactExportTag::class);
            /** @var array<ContactExportTag>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tags'");
    }

    /**
     * Gets the unsubscribes property value. Opt-outs for the contact's addresses
     * @return array<ContactExportUnsubscribe>|null
    */
    public function getUnsubscribes(): ?array {
        $val = $this->getBackingStore()->get('unsubscribes');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ContactExportUnsubscribe::class);
            /** @var array<ContactExportUnsubscribe>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsubscribes'");
    }

    /**
     * Gets the visitors property value. Visitors bound to the contact
     * @return array<ContactExportVisitor>|null
    */
    public function getVisitors(): ?array {
        $val = $this->getBackingStore()->get('visitors');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ContactExportVisitor::class);
            /** @var array<ContactExportVisitor>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'visitors'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('broadcastRecipients', $this->getBroadcastRecipients());
        $writer->writeCollectionOfObjectValues('confirmations', $this->getConfirmations());
        $writer->writeObjectValue('contact', $this->getContact());
        $writer->writeCollectionOfObjectValues('events', $this->getEvents());
        $writer->writeCollectionOfObjectValues('outboundMessages', $this->getOutboundMessages());
        $writer->writeCollectionOfObjectValues('suppressions', $this->getSuppressions());
        $writer->writeCollectionOfObjectValues('tags', $this->getTags());
        $writer->writeCollectionOfObjectValues('unsubscribes', $this->getUnsubscribes());
        $writer->writeCollectionOfObjectValues('visitors', $this->getVisitors());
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
     * Sets the broadcastRecipients property value. The contact's recipient rows in broadcasts
     * @param array<ContactExportBroadcastRecipient>|null $value Value to set for the broadcastRecipients property.
    */
    public function setBroadcastRecipients(?array $value): void {
        $this->getBackingStore()->set('broadcastRecipients', $value);
    }

    /**
     * Sets the confirmations property value. Confirmations for the contact's addresses
     * @param array<ContactExportConfirmation>|null $value Value to set for the confirmations property.
    */
    public function setConfirmations(?array $value): void {
        $this->getBackingStore()->set('confirmations', $value);
    }

    /**
     * Sets the contact property value. The contact
     * @param ContactExportContact|null $value Value to set for the contact property.
    */
    public function setContact(?ContactExportContact $value): void {
        $this->getBackingStore()->set('contact', $value);
    }

    /**
     * Sets the events property value. All events of the contact and its visitors
     * @param array<ContactExportEvent>|null $value Value to set for the events property.
    */
    public function setEvents(?array $value): void {
        $this->getBackingStore()->set('events', $value);
    }

    /**
     * Sets the outboundMessages property value. Delivery metadata of messages sent to the contact's addresses
     * @param array<ContactExportOutboundMessage>|null $value Value to set for the outboundMessages property.
    */
    public function setOutboundMessages(?array $value): void {
        $this->getBackingStore()->set('outboundMessages', $value);
    }

    /**
     * Sets the suppressions property value. Suppressions for the contact's addresses
     * @param array<ContactExportSuppression>|null $value Value to set for the suppressions property.
    */
    public function setSuppressions(?array $value): void {
        $this->getBackingStore()->set('suppressions', $value);
    }

    /**
     * Sets the tags property value. Tags the contact carries
     * @param array<ContactExportTag>|null $value Value to set for the tags property.
    */
    public function setTags(?array $value): void {
        $this->getBackingStore()->set('tags', $value);
    }

    /**
     * Sets the unsubscribes property value. Opt-outs for the contact's addresses
     * @param array<ContactExportUnsubscribe>|null $value Value to set for the unsubscribes property.
    */
    public function setUnsubscribes(?array $value): void {
        $this->getBackingStore()->set('unsubscribes', $value);
    }

    /**
     * Sets the visitors property value. Visitors bound to the contact
     * @param array<ContactExportVisitor>|null $value Value to set for the visitors property.
    */
    public function setVisitors(?array $value): void {
        $this->getBackingStore()->set('visitors', $value);
    }

}

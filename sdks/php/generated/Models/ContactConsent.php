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
 * A Contact's consent on every Channel it has, or had, a Destination on
*/
class ContactConsent implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactConsent and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactConsent
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactConsent {
        return new ContactConsent();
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
     * Gets the automations property value. Every Automation a Sending source or a message of the read names, by id, so a reader names them without reading each
     * @return array<ConsentAutomation>|null
    */
    public function getAutomations(): ?array {
        $val = $this->getBackingStore()->get('automations');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ConsentAutomation::class);
            /** @var array<ConsentAutomation>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automations'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the broadcasts property value. Every Broadcast a message of the read names, by id
     * @return array<ConsentBroadcast>|null
    */
    public function getBroadcasts(): ?array {
        $val = $this->getBackingStore()->get('broadcasts');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ConsentBroadcast::class);
            /** @var array<ConsentBroadcast>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'broadcasts'");
    }

    /**
     * Gets the channels property value. One entry per Channel the Contact has a Destination on, or had one whose consent facts are kept, in the order email, sms, telegram; empty when it has none. An entry of a Channel the Contact has no Destination on now reads `none` with only its history
     * @return array<ChannelConsent>|null
    */
    public function getChannels(): ?array {
        $val = $this->getBackingStore()->get('channels');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ChannelConsent::class);
            /** @var array<ChannelConsent>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channels'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automations' => fn(ParseNode $n) => $o->setAutomations($n->getCollectionOfObjectValues([ConsentAutomation::class, 'createFromDiscriminatorValue'])),
            'broadcasts' => fn(ParseNode $n) => $o->setBroadcasts($n->getCollectionOfObjectValues([ConsentBroadcast::class, 'createFromDiscriminatorValue'])),
            'channels' => fn(ParseNode $n) => $o->setChannels($n->getCollectionOfObjectValues([ChannelConsent::class, 'createFromDiscriminatorValue'])),
            'topics' => fn(ParseNode $n) => $o->setTopics($n->getCollectionOfObjectValues([ConsentTopic::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the topics property value. Every Topic a Sending source of the read names, by id, with the name it has now
     * @return array<ConsentTopic>|null
    */
    public function getTopics(): ?array {
        $val = $this->getBackingStore()->get('topics');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, ConsentTopic::class);
            /** @var array<ConsentTopic>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'topics'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('automations', $this->getAutomations());
        $writer->writeCollectionOfObjectValues('broadcasts', $this->getBroadcasts());
        $writer->writeCollectionOfObjectValues('channels', $this->getChannels());
        $writer->writeCollectionOfObjectValues('topics', $this->getTopics());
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
     * Sets the automations property value. Every Automation a Sending source or a message of the read names, by id, so a reader names them without reading each
     * @param array<ConsentAutomation>|null $value Value to set for the automations property.
    */
    public function setAutomations(?array $value): void {
        $this->getBackingStore()->set('automations', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the broadcasts property value. Every Broadcast a message of the read names, by id
     * @param array<ConsentBroadcast>|null $value Value to set for the broadcasts property.
    */
    public function setBroadcasts(?array $value): void {
        $this->getBackingStore()->set('broadcasts', $value);
    }

    /**
     * Sets the channels property value. One entry per Channel the Contact has a Destination on, or had one whose consent facts are kept, in the order email, sms, telegram; empty when it has none. An entry of a Channel the Contact has no Destination on now reads `none` with only its history
     * @param array<ChannelConsent>|null $value Value to set for the channels property.
    */
    public function setChannels(?array $value): void {
        $this->getBackingStore()->set('channels', $value);
    }

    /**
     * Sets the topics property value. Every Topic a Sending source of the read names, by id, with the name it has now
     * @param array<ConsentTopic>|null $value Value to set for the topics property.
    */
    public function setTopics(?array $value): void {
        $this->getBackingStore()->set('topics', $value);
    }

}

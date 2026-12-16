<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * Request body for recording an unsubscribe
*/
class CreateUnsubscribeInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new CreateUnsubscribeInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setChannel(new ConsentChannel('email'));
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return CreateUnsubscribeInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): CreateUnsubscribeInput {
        return new CreateUnsubscribeInput();
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the channel property value. The Channel the destination opted out on; `email` when omitted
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
     * Gets the destination property value. What opted out: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (stored in E.164). A Telegram opt-out covers every bot of the Workspace; an SMS opt-out covers every sender of the Workspace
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
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(ConsentChannel::class)),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getStringValue()),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getObjectValue([SendingSourceInput::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the sendingSource property value. The sending source to opt out of: `broadcasts`, an Automation or a Topic of the Workspace, archived or not, or `everything` (leave entirely). On a Topic, `sendingSource` is `{ "kind": "topic", "topicId": "…" }`. Required on `email`, with no default: a request without it is refused with a validation problem naming `sendingSource`, since `broadcasts` is too little for a person who left all marketing and `everything` too much for one who left a newsletter. Optional on `telegram` and `sms`, where only `everything` (the default) is accepted: a person stops all of the Workspace's messages on the Channel
     * @return SendingSourceInput|null
    */
    public function getSendingSource(): ?SendingSourceInput {
        $val = $this->getBackingStore()->get('sendingSource');
        if (is_null($val) || $val instanceof SendingSourceInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingSource'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeStringValue('destination', $this->getDestination());
        $writer->writeObjectValue('sendingSource', $this->getSendingSource());
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the channel property value. The Channel the destination opted out on; `email` when omitted
     * @param ConsentChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?ConsentChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the destination property value. What opted out: an email address on `email`, a Telegram user id (digits) on `telegram`, a phone number with its country code on `sms` (stored in E.164). A Telegram opt-out covers every bot of the Workspace; an SMS opt-out covers every sender of the Workspace
     * @param string|null $value Value to set for the destination property.
    */
    public function setDestination(?string $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the sendingSource property value. The sending source to opt out of: `broadcasts`, an Automation or a Topic of the Workspace, archived or not, or `everything` (leave entirely). On a Topic, `sendingSource` is `{ "kind": "topic", "topicId": "…" }`. Required on `email`, with no default: a request without it is refused with a validation problem naming `sendingSource`, since `broadcasts` is too little for a person who left all marketing and `everything` too much for one who left a newsletter. Optional on `telegram` and `sms`, where only `everything` (the default) is accepted: a person stops all of the Workspace's messages on the Channel
     * @param SendingSourceInput|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?SendingSourceInput $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

}

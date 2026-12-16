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
 * The Inbound adapter an Integration reads its provider's callbacks with, and its settings, as an update writes it, discriminated by `adapter`. Changing the adapter requires its settings in full: no secret carries over. An Amazon SES integration may take `ses`; an SMTP integration may also take `postmark`, `mailgun` or `generic`; an SMS over HTTP integration may take `generic`; a Telegram integration always reads with `telegram`, and a Twilio integration with `twilio`, which no other integration takes
*/
class InboundInput implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new InboundInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return InboundInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): InboundInput {
        return new InboundInput();
    }

    /**
     * Gets the adapter property value. The adapter property
     * @return InboundInput_adapter|null
    */
    public function getAdapter(): ?InboundInput_adapter {
        $val = $this->getBackingStore()->get('adapter');
        if (is_null($val) || $val instanceof InboundInput_adapter) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'adapter'");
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
     * Gets the authToken property value. The Auth Token of the Twilio account, which signs every callback even when messages are sent with an API key. Rotates as `secret` of SES's event-publishing form does. A Twilio account that sends with its Auth Token has its callbacks signed with that token when a create leaves the adapter out
     * @return string|null
    */
    public function getAuthToken(): ?string {
        $val = $this->getBackingStore()->get('authToken');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'authToken'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'adapter' => fn(ParseNode $n) => $o->setAdapter($n->getEnumValue(InboundInput_adapter::class)),
            'authToken' => fn(ParseNode $n) => $o->setAuthToken($n->getStringValue()),
            'form' => fn(ParseNode $n) => $o->setForm($n->getObjectValue([SesFormInput::class, 'createFromDiscriminatorValue'])),
            'receivesReplies' => fn(ParseNode $n) => $o->setReceivesReplies($n->getBooleanValue()),
            'reports' => fn(ParseNode $n) => $o->setReports($n->getCollectionOfEnumValues(GenericReport::class)),
            'secret' => fn(ParseNode $n) => $o->setSecret($n->getStringValue()),
            'signingKey' => fn(ParseNode $n) => $o->setSigningKey($n->getStringValue()),
            'user' => fn(ParseNode $n) => $o->setUser($n->getStringValue()),
        ];
    }

    /**
     * Gets the form property value. The form SES's callbacks are read in, with its settings, as an update writes it. Changing the form requires the new form's settings in full: no secret carries over
     * @return SesFormInput|null
    */
    public function getForm(): ?SesFormInput {
        $val = $this->getBackingStore()->get('form');
        if (is_null($val) || $val instanceof SesFormInput) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'form'");
    }

    /**
     * Gets the receivesReplies property value. Whether the SMS over HTTP translator forwards Inbound messages, independently of its Delivery notices. Defaults to false when omitted.
     * @return bool|null
    */
    public function getReceivesReplies(): ?bool {
        $val = $this->getBackingStore()->get('receivesReplies');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'receivesReplies'");
    }

    /**
     * Gets the reports property value. The kinds of notice, besides bounces, delays and drops, that this sender reports: a kind left out is stored but counts in no rate and no run of soft bounces. May be empty
     * @return array<GenericReport>|null
    */
    public function getReports(): ?array {
        $val = $this->getBackingStore()->get('reports');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, GenericReport::class);
            /** @var array<GenericReport>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reports'");
    }

    /**
     * Gets the secret property value. The basic auth password set in the webhook URL. Rotates as `secret` of SES's event-publishing form does
     * @return string|null
    */
    public function getSecret(): ?string {
        $val = $this->getBackingStore()->get('secret');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'secret'");
    }

    /**
     * Gets the signingKey property value. The account-wide HTTP webhook signing key (Mailgun's Settings, API Security; not an API key). Rotates as `secret` of SES's event-publishing form does
     * @return string|null
    */
    public function getSigningKey(): ?string {
        $val = $this->getBackingStore()->get('signingKey');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'signingKey'");
    }

    /**
     * Gets the user property value. The basic auth user name set in the webhook URL
     * @return string|null
    */
    public function getUser(): ?string {
        $val = $this->getBackingStore()->get('user');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'user'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeEnumValue('adapter', $this->getAdapter());
        $writer->writeStringValue('authToken', $this->getAuthToken());
        $writer->writeObjectValue('form', $this->getForm());
        $writer->writeBooleanValue('receivesReplies', $this->getReceivesReplies());
        $writer->writeCollectionOfEnumValues('reports', $this->getReports());
        $writer->writeStringValue('secret', $this->getSecret());
        $writer->writeStringValue('signingKey', $this->getSigningKey());
        $writer->writeStringValue('user', $this->getUser());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the adapter property value. The adapter property
     * @param InboundInput_adapter|null $value Value to set for the adapter property.
    */
    public function setAdapter(?InboundInput_adapter $value): void {
        $this->getBackingStore()->set('adapter', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the authToken property value. The Auth Token of the Twilio account, which signs every callback even when messages are sent with an API key. Rotates as `secret` of SES's event-publishing form does. A Twilio account that sends with its Auth Token has its callbacks signed with that token when a create leaves the adapter out
     * @param string|null $value Value to set for the authToken property.
    */
    public function setAuthToken(?string $value): void {
        $this->getBackingStore()->set('authToken', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the form property value. The form SES's callbacks are read in, with its settings, as an update writes it. Changing the form requires the new form's settings in full: no secret carries over
     * @param SesFormInput|null $value Value to set for the form property.
    */
    public function setForm(?SesFormInput $value): void {
        $this->getBackingStore()->set('form', $value);
    }

    /**
     * Sets the receivesReplies property value. Whether the SMS over HTTP translator forwards Inbound messages, independently of its Delivery notices. Defaults to false when omitted.
     * @param bool|null $value Value to set for the receivesReplies property.
    */
    public function setReceivesReplies(?bool $value): void {
        $this->getBackingStore()->set('receivesReplies', $value);
    }

    /**
     * Sets the reports property value. The kinds of notice, besides bounces, delays and drops, that this sender reports: a kind left out is stored but counts in no rate and no run of soft bounces. May be empty
     * @param array<GenericReport>|null $value Value to set for the reports property.
    */
    public function setReports(?array $value): void {
        $this->getBackingStore()->set('reports', $value);
    }

    /**
     * Sets the secret property value. The basic auth password set in the webhook URL. Rotates as `secret` of SES's event-publishing form does
     * @param string|null $value Value to set for the secret property.
    */
    public function setSecret(?string $value): void {
        $this->getBackingStore()->set('secret', $value);
    }

    /**
     * Sets the signingKey property value. The account-wide HTTP webhook signing key (Mailgun's Settings, API Security; not an API key). Rotates as `secret` of SES's event-publishing form does
     * @param string|null $value Value to set for the signingKey property.
    */
    public function setSigningKey(?string $value): void {
        $this->getBackingStore()->set('signingKey', $value);
    }

    /**
     * Sets the user property value. The basic auth user name set in the webhook URL
     * @param string|null $value Value to set for the user property.
    */
    public function setUser(?string $value): void {
        $this->getBackingStore()->set('user', $value);
    }

}

<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Workspace's own Twilio account on the `sms` channel. Saving it reads the sender with the credentials (a wrong or revoked key is a 422) and points the sender's inbound messages, and a Messaging Service's delivery reports, at the integration's hook. The Auth Token that signs Twilio's callbacks is the `twilio` Preset's `auth_token` param, kept and rotated apart from these credentials
*/
class TwilioConfigInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TwilioConfigInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TwilioConfigInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TwilioConfigInput {
        return new TwilioConfigInput();
    }

    /**
     * Gets the accountSid property value. The Account SID (`AC…`)
     * @return string|null
    */
    public function getAccountSid(): ?string {
        $val = $this->getBackingStore()->get('accountSid');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'accountSid'");
    }

    /**
     * Gets the apiKeySid property value. An API key's SID (`SK…`) to send with; omit or null to send with the Account SID and its Auth Token
     * @return TwilioConfigInput_apiKeySid|null
    */
    public function getApiKeySid(): ?TwilioConfigInput_apiKeySid {
        $val = $this->getBackingStore()->get('apiKeySid');
        if (is_null($val) || $val instanceof TwilioConfigInput_apiKeySid) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'apiKeySid'");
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
            'accountSid' => fn(ParseNode $n) => $o->setAccountSid($n->getStringValue()),
            'apiKeySid' => fn(ParseNode $n) => $o->setApiKeySid($n->getObjectValue([TwilioConfigInput_apiKeySid::class, 'createFromDiscriminatorValue'])),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(TwilioConfigInput_kind::class)),
            'secret' => fn(ParseNode $n) => $o->setSecret($n->getStringValue()),
        ];
    }

    /**
     * Gets the from property value. What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG…`)
     * @return string|null
    */
    public function getFrom(): ?string {
        $val = $this->getBackingStore()->get('from');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'from'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return TwilioConfigInput_kind|null
    */
    public function getKind(): ?TwilioConfigInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof TwilioConfigInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the secret property value. The API key's secret, or the Auth Token when no API key is given. Write-only: blank on an update keeps the stored one while the Account SID and the API key stay the same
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('accountSid', $this->getAccountSid());
        $writer->writeObjectValue('apiKeySid', $this->getApiKeySid());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeStringValue('secret', $this->getSecret());
    }

    /**
     * Sets the accountSid property value. The Account SID (`AC…`)
     * @param string|null $value Value to set for the accountSid property.
    */
    public function setAccountSid(?string $value): void {
        $this->getBackingStore()->set('accountSid', $value);
    }

    /**
     * Sets the apiKeySid property value. An API key's SID (`SK…`) to send with; omit or null to send with the Account SID and its Auth Token
     * @param TwilioConfigInput_apiKeySid|null $value Value to set for the apiKeySid property.
    */
    public function setApiKeySid(?TwilioConfigInput_apiKeySid $value): void {
        $this->getBackingStore()->set('apiKeySid', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the from property value. What messages go out from: a phone number of the account in E.164 (`+15017250604`), an alphanumeric sender ID of up to 11 characters, or a Messaging Service SID (`MG…`)
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param TwilioConfigInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?TwilioConfigInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the secret property value. The API key's secret, or the Auth Token when no API key is given. Write-only: blank on an update keeps the stored one while the Account SID and the API key stay the same
     * @param string|null $value Value to set for the secret property.
    */
    public function setSecret(?string $value): void {
        $this->getBackingStore()->set('secret', $value);
    }

}

<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Twilio account sending with its Auth Token as an update writes it: a blank secret keeps the stored one
*/
class TwilioAuthTokenConfigInput implements BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TwilioAuthTokenConfigInput and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TwilioAuthTokenConfigInput
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TwilioAuthTokenConfigInput {
        return new TwilioAuthTokenConfigInput();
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
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(TwilioAuthTokenConfigInput_kind::class)),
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
     * @return TwilioAuthTokenConfigInput_kind|null
    */
    public function getKind(): ?TwilioAuthTokenConfigInput_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof TwilioAuthTokenConfigInput_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the secret property value. The account's Auth Token. Write-only: blank on an update keeps the stored one while the Account SID stays the same, a create requires it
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
     * @param TwilioAuthTokenConfigInput_kind|null $value Value to set for the kind property.
    */
    public function setKind(?TwilioAuthTokenConfigInput_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the secret property value. The account's Auth Token. Write-only: blank on an update keeps the stored one while the Account SID stays the same, a create requires it
     * @param string|null $value Value to set for the secret property.
    */
    public function setSecret(?string $value): void {
        $this->getBackingStore()->set('secret', $value);
    }

}

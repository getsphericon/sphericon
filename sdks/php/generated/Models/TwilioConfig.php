<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * A Twilio account without its secret
*/
class TwilioConfig implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TwilioConfig and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TwilioConfig
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TwilioConfig {
        return new TwilioConfig();
    }

    /**
     * Gets the accountSid property value. The Account SID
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
     * Gets the apiKeySid property value. The API key messages are sent with; null when they are sent with the Auth Token
     * @return TwilioConfig_apiKeySid|null
    */
    public function getApiKeySid(): ?TwilioConfig_apiKeySid {
        $val = $this->getBackingStore()->get('apiKeySid');
        if (is_null($val) || $val instanceof TwilioConfig_apiKeySid) {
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
     * Gets the callbacksSet property value. Whether connecting pointed the sender's callbacks at the hook. False for an alphanumeric sender ID, which receives nothing, and when the credentials may not change the sender: then paste `hookUrl` into Twilio as the sender's inbound and status callback
     * @return bool|null
    */
    public function getCallbacksSet(): ?bool {
        $val = $this->getBackingStore()->get('callbacksSet');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'callbacksSet'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'accountSid' => fn(ParseNode $n) => $o->setAccountSid($n->getStringValue()),
            'apiKeySid' => fn(ParseNode $n) => $o->setApiKeySid($n->getObjectValue([TwilioConfig_apiKeySid::class, 'createFromDiscriminatorValue'])),
            'callbacksSet' => fn(ParseNode $n) => $o->setCallbacksSet($n->getBooleanValue()),
            'from' => fn(ParseNode $n) => $o->setFrom($n->getStringValue()),
            'fromKind' => fn(ParseNode $n) => $o->setFromKind($n->getEnumValue(SmsFromKind::class)),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(TwilioConfig_kind::class)),
        ];
    }

    /**
     * Gets the from property value. What messages go out from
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
     * Gets the fromKind property value. What kind of sender `from` is
     * @return SmsFromKind|null
    */
    public function getFromKind(): ?SmsFromKind {
        $val = $this->getBackingStore()->get('fromKind');
        if (is_null($val) || $val instanceof SmsFromKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'fromKind'");
    }

    /**
     * Gets the kind property value. The kind property
     * @return TwilioConfig_kind|null
    */
    public function getKind(): ?TwilioConfig_kind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof TwilioConfig_kind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeStringValue('accountSid', $this->getAccountSid());
        $writer->writeObjectValue('apiKeySid', $this->getApiKeySid());
        $writer->writeBooleanValue('callbacksSet', $this->getCallbacksSet());
        $writer->writeStringValue('from', $this->getFrom());
        $writer->writeEnumValue('fromKind', $this->getFromKind());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the accountSid property value. The Account SID
     * @param string|null $value Value to set for the accountSid property.
    */
    public function setAccountSid(?string $value): void {
        $this->getBackingStore()->set('accountSid', $value);
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the apiKeySid property value. The API key messages are sent with; null when they are sent with the Auth Token
     * @param TwilioConfig_apiKeySid|null $value Value to set for the apiKeySid property.
    */
    public function setApiKeySid(?TwilioConfig_apiKeySid $value): void {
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
     * Sets the callbacksSet property value. Whether connecting pointed the sender's callbacks at the hook. False for an alphanumeric sender ID, which receives nothing, and when the credentials may not change the sender: then paste `hookUrl` into Twilio as the sender's inbound and status callback
     * @param bool|null $value Value to set for the callbacksSet property.
    */
    public function setCallbacksSet(?bool $value): void {
        $this->getBackingStore()->set('callbacksSet', $value);
    }

    /**
     * Sets the from property value. What messages go out from
     * @param string|null $value Value to set for the from property.
    */
    public function setFrom(?string $value): void {
        $this->getBackingStore()->set('from', $value);
    }

    /**
     * Sets the fromKind property value. What kind of sender `from` is
     * @param SmsFromKind|null $value Value to set for the fromKind property.
    */
    public function setFromKind(?SmsFromKind $value): void {
        $this->getBackingStore()->set('fromKind', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param TwilioConfig_kind|null $value Value to set for the kind property.
    */
    public function setKind(?TwilioConfig_kind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

}
